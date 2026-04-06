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

package helper

import (
	"encoding/json"
	"fmt"
	"sync"

	log "github.com/sirupsen/logrus"

	"github.com/gorilla/websocket"
)

/**
 * Websocket from here on
 */
func EmitLogs(mutex *sync.Mutex, m *Message, wsConn *websocket.Conn) {
	mutex.Lock()
	defer mutex.Unlock()
	tm := MessageWebsocket{
		Id:                      m.Id,
		OrganizationName:        m.OrganizationName,
		OrganizationID:          m.OrganizationID,
		ApplicationName:         m.ApplicationName,
		ApplicationID:           m.ApplicationID,
		EnvironmentName:         m.EnvironmentName,
		EnvironmentID:           m.EnvironmentID,
		EnvironmentResourceName: m.EnvironmentResourceName,
		EnvironmentResourceID:   m.EnvironmentResourceID,
		ProjectName:             m.ProjectName,
		ProjectID:               m.ProjectID,
		Type:                    m.Type,
		Scope:                   m.Scope,
		ScopeID:                 fmt.Sprint(m.ScopeID),
		Action:                  m.Action,
		Body:                    m.Body,
		SendBy:                  m.SendBy,
		User:                    m.User,
		TriggeredBy:             m.TriggeredBy,
		Seen:                    m.Seen,
		CreateTimestamp:         m.CreateTimestamp,
		UpdateTimestamp:         m.UpdateTimestamp,
	}
	mp := &map[string]interface{}{
		"type":    "notifications",
		"message": tm,
	}
	data, err := json.Marshal(mp)
	if err != nil {
		log.Error(err)
		return
	}
	err = wsConn.WriteMessage(websocket.BinaryMessage, data)
	if err != nil {
		log.Error(err)
		return
	}
}
