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

package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/berrybytes/01cloud-notification/helper"
	pb "github.com/berrybytes/01cloud-notification/proto/notification"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/mongo"
)

type Mongodb struct {
	Client *Client
}

type Mongo struct {
	Client *mongo.Client
}

func (m *Mongo) StoreMessage(data helper.Message) *helper.Message {
	log.Debugf("\nStoring to data store %v\n", data.Type)
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)
	old, _ := m.GetMessage(data.Id)
	if old != nil {
		data.Id = helper.RandInt()
	}
	err := CreateData(cName, data)
	if err != nil {
		log.Error(err)
	}
	return &data

}

func (m *Mongo) GetMessages(req *pb.QueryRequest) []*helper.Message {
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)
	data, err := GetMessages(cName, req)
	var events []*helper.Message

	if err != nil {
		log.Error(err)
		return events
	}
	for _, item := range data {
		jsonbody, err := json.Marshal(item)
		if err != nil {
			log.Debug(err)
			continue
		}
		meta := helper.Message{}
		if err := json.Unmarshal(jsonbody, &meta); err != nil {
			log.Debug(err)
			continue
		}
		events = append(events, &meta)
	}
	return events
}

func (m *Mongo) GetMessage(id int64) (*helper.Message, string) {
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)
	data, err := GetMessage(cName, int64(id))
	if err != nil {
		log.Error(err)
		return nil, ""
	}
	jsonBody, err := json.Marshal(data)
	if err != nil {
		log.Error(err)
		return &helper.Message{}, ""
	}
	meta := &helper.Message{}
	if err := json.Unmarshal(jsonBody, meta); err != nil {
		log.Error(err)
		return &helper.Message{}, ""
	}
	return meta, fmt.Sprint(meta.Id)
}

func (m *Mongo) UpdateMessage(data *helper.Message) error {
	log.Debugf("\nUpdating to data store %v\n", data.Type)
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)
	old, _ := m.GetMessage(data.Id)
	if old.Id != data.Id {
		return errors.New("data not found")
	}
	if old.Seen != data.Seen {
		old.Seen = data.Seen
	}
	if data.User > 0 {
		old.User = data.User
	}
	if len(data.Body) > 0 {
		old.Body = data.Body
	}
	if len(data.Type) > 0 {
		old.Type = data.Type
	}
	if len(data.SendBy) > 0 {
		old.SendBy = data.SendBy
	}
	old.UpdateTimestamp = time.Now().Unix()
	err := UpdateData(cName, old)
	if err != nil {
		log.Error(err)
		return err
	}
	return nil

}
func (m *Mongo) DeleteMessage(id int64) error {
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)
	err := DeleteData(cName, id)
	if err != nil {
		log.Errorf("%v\n", err)
		return err
	}
	return nil

}

func (m *Mongo) MarkAllAsRead(user int64) error {
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)
	data, err := MarkAsRead(cName, user)
	if err != nil {
		log.Error(err)
		return err
	}
	for _, item := range data {
		jsonBody, err := json.Marshal(item)
		if err != nil {
			log.Debug(err)
			continue
		}
		meta := &helper.Message{}
		if err := json.Unmarshal(jsonBody, meta); err != nil {
			log.Debug(err)
			continue
		}
		meta.UpdateTimestamp = time.Now().Unix()
		meta.Seen = true
		err = UpdateData(cName, meta)
		if err != nil {
			log.Error(err)
		}
	}
	err = CleanupOldData(cName)
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}

func NewMongo() *Mongo {
	client := MongoDBClient()
	return &Mongo{Client: client}
}

func (m *Mongo) StoreActivityLog(data *helper.Event) error {
	log.Debugf("\nStoring to data store %v\n", data.Type)
	err := CreateData(helper.CollectionEventLog, data)
	if err != nil {
		log.Error(err)
	}
	return nil
}

func (m *Mongo) GetActivityLog(namespace, objectName string, offset uint64, limit uint64) ([]map[string]interface{}, error) {
	query := []helper.Query{{
		QueryKey:   "metadata.namespace",
		QueryValue: namespace,
	}}
	if objectName != "" {
		query = append(query, helper.Query{
			QueryKey:   "involvedObject.kind",
			QueryValue: objectName,
		})
	}
	orderData := helper.GetOptions{
		SortBy:   -1,
		SortName: "metadata.creationTimestamp",
		Limit:    int64(limit),
		Page:     int64(offset),
		Query:    query,
	}
	data, err := GetFilteredData(helper.CollectionEventLog, orderData)
	if err != nil {
		return nil, err
	}
	return data, nil

}
