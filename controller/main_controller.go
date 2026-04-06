// Copyright 2026 The 01cloud Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package controller

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/berrybytes/01cloud-notification/helper"
	st "github.com/berrybytes/01cloud-notification/helper/store"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres" //postgres database driver
	log "github.com/sirupsen/logrus"
)

func ValidateInput(data *helper.Message) error {
	if data.Body == "" {
		return errors.New("body text should not be empty")
	}
	if data.Type == "" {
		data.Type = "success"
	}
	data.CreateTimestamp = time.Now().Unix()
	data.UpdateTimestamp = time.Now().Unix()
	data.Seen = false
	data.Id = helper.RandInt()
	return nil
}

func StoreAndNotify(data *helper.Message, users []int64) {
	store := st.NewStore().GetStore()
	for _, uid := range users {
		data.User = uid
		data.Id = helper.RandInt()
		store.StoreMessage(*data)
		SendWebsocket(data)
	}
}

func SendWebsocket(input *helper.Message) {
	wsConn, mutex := helper.WebsocketConn(fmt.Sprintf("user-%d", input.User))
	defer helper.CloseWebsocketConn(wsConn)
	helper.EmitLogs(mutex, input, wsConn)
}

func GetEffectiveUsers(input *helper.Message) ([]int64, string) {
	if input.User != 0 {
		return []int64{input.User}, ""
	}
	// connect db to get all effective users
	users := []int64{}
	DbUrl := os.Getenv("DB_URL")
	db, err := gorm.Open("postgres", DbUrl)
	if err != nil {
		log.Errorf("Cannot connect to postgres database %v", err)
		return users, ""
	}
	defer func() { _ = db.Close() }()
	var rows *sql.Rows
	var username string
	db.Raw("select firstname from users where id=?", input.TriggeredBy).Scan(&username)
	if input.Scope == "project" {
		rows, err = db.Debug().Table("users").Select("distinct id").Where("id in"+
			" (select user_id from authorizations where deleted_at is NULL and project_id = ?) or id in (select user_id"+
			" from projects where deleted_at is NULL and id = ?)", input.ProjectID, input.ProjectID).Rows()

	} else if input.Scope == "application" {
		rows, err = db.Debug().Table("users").Select("distinct id").Where("id in"+
			" (select user_id from authorizations where deleted_at is NULL and (application_id = ? or (application_id = 0 and project_id ="+
			" (select applications.project_id from applications where applications.deleted_at is NULL and applications.id = ?))))"+
			" or id in (select user_id from projects inner join applications on applications.project_id"+
			" = projects.id where projects.deleted_at is NULL and applications.deleted_at is NULL and applications.id = ?)", input.ApplicationID, input.ApplicationID, input.ApplicationID).Rows()
	} else if input.Scope == "environment" {
		rows, err = db.Debug().Table("users").Select("distinct id").Where("id in (select user_id "+
			"from authorizations where authorizations.deleted_at is NULL and (environment_id = ? or project_id = (select applications.project_id "+
			"from applications where applications.deleted_at is NULL and applications.id = (select environments.application_id from environments "+
			"where environments.deleted_at is NULL and environments.id = ?)))) or id in (select user_id from projects inner join applications as a"+
			" on a.project_id = projects.id inner join environments as e on e.application_id = a.id "+
			"where e.id = ? and projects.deleted_at is NULL and a.deleted_at is NULL and e.deleted_at is NULL)",
			input.EnvironmentID, input.EnvironmentID, input.EnvironmentID).Rows()
	} else if input.Scope == "organization" {
		rows, err = db.Debug().Table("users").Select("distinct_id").Where("id in"+
			"(select user_id from organization_members where deleted_at is NULL and organization_id=? and user_role=1) or id in"+
			"(select user_id from organizations where deleted_at is NULL and id=?)", input.OrganizationID, input.OrganizationID).Rows()
	}
	if err != nil {
		log.Error(err)
	}
	if rows != nil {
		for rows.Next() {
			var i int64
			err = rows.Scan(&i)
			if err != nil {
				log.Error(err)
				continue
			}
			users = append(users, i)
		}
	}
	return users, username
}

func PubSubListener(data interface{}) error {
	input := &helper.Message{}
	dat := data.([]byte)
	err := json.Unmarshal(dat, &input)
	if err != nil {
		log.Error(err)
		return err
	}
	err = ValidateInput(input)
	if err != nil {
		log.Error(err)
		return err
	}
	users, username := GetEffectiveUsers(input)
	if username != "" {
		input.TriggeredByName = username
	}

	log.Infof("users %v with input %v", users, *input)
	StoreAndNotify(input, users)
	return nil
}
