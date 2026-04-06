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
	"time"

	pb "github.com/berrybytes/01cloud-notification/proto/notification"
)

type Message struct {
	Id                      int64  `json:"id"`
	OrganizationName        string `json:"orgination_name"`
	OrganizationID          int64  `json:"orgination_id"`
	ApplicationName         string `json:"application_name"`
	ApplicationID           int64  `json:"application_id"`
	EnvironmentName         string `json:"environment_name"`
	EnvironmentID           int64  `json:"environment_id"`
	EnvironmentResourceName string `json:"environment_resource_name"`
	EnvironmentResourceID   int64  `json:"environment_resource_id"`
	ProjectName             string `json:"project_name"`
	ProjectID               int64  `json:"project_id"`
	Type                    string `json:"type"` // success/info/warning/error
	Scope                   string `json:"scope"`
	ScopeID                 int64  `json:"scope_id"`
	Action                  string `json:"action"`
	Body                    string `json:"body"`
	SendBy                  string `json:"seen_by"`
	User                    int64  `json:"user"`
	UserName                string `json:"user_name"`
	TriggeredBy             int64  `json:"trigger_by"`
	TriggeredByName         string `json:"trigger_by_name"`
	Seen                    bool   `json:"seen"`
	CreateTimestamp         int64  `json:"create_timestamp"`
	UpdateTimestamp         int64  `json:"update_timestamp"`
}

type MessageWebsocket struct {
	Id                      int64  `json:"id"`
	OrganizationName        string `json:"organization_name"`
	OrganizationID          int64  `json:"organization_id"`
	ApplicationName         string `json:"application_name"`
	ApplicationID           int64  `json:"application_id"`
	EnvironmentName         string `json:"environment_name"`
	EnvironmentID           int64  `json:"environment_id"`
	EnvironmentResourceName string `json:"environment_resource_name"`
	EnvironmentResourceID   int64  `json:"environment_resource_id"`
	ProjectName             string `json:"project_name"`
	ProjectID               int64  `json:"project_id"`
	Type                    string `json:"type"` // success/info/warning/error
	Scope                   string `json:"scope"`
	ScopeID                 string `json:"scope_id"`
	Action                  string `json:"action"`
	Body                    string `json:"body"`
	SendBy                  string `json:"send_by"`
	User                    int64  `json:"user"`
	UserName                int64  `json:"user_name"`
	TriggeredBy             int64  `json:"triggered_by"`
	TriggeredByName         int64  `json:"triggered_by_name"`
	Seen                    bool   `json:"seen"`
	CreateTimestamp         int64  `json:"create_timestamp"`
	UpdateTimestamp         int64  `json:"update_timestamp"`
}

func (m *Message) FromGrpc(pb *pb.Message) {
	m.Body = pb.Body
	m.User = pb.User
	m.UserName = pb.UserName
	m.SendBy = pb.SendBy
	m.Scope = pb.Scope
	m.ScopeID = pb.ScopeId
	m.Action = pb.Action
	m.Type = pb.Type
	m.ApplicationID = pb.ApplicationId
	m.ApplicationName = pb.ApplicationName
	m.EnvironmentID = pb.EnvironmentId
	m.EnvironmentName = pb.EnvironmentName
	m.EnvironmentResourceID = pb.EnvironmentResourceId
	m.EnvironmentResourceName = pb.EnvironmentResourceName
	m.ProjectID = pb.ProjectId
	m.ProjectName = pb.ProjectName
	m.OrganizationID = pb.OrganizationId
	m.OrganizationName = pb.OrganizationName
	m.TriggeredBy = pb.TriggeredBy
	m.TriggeredByName = pb.TriggeredByName
	m.UpdateTimestamp = pb.UpdateTimestamp
	m.CreateTimestamp = pb.CreateTimestamp
	m.Seen = pb.Seen
	m.Id = pb.Id
}

func (m *Message) ToGrpc(pb *pb.Message) {
	pb.Body = m.Body
	pb.User = m.User
	pb.UserName = m.UserName
	pb.SendBy = m.SendBy
	pb.Scope = m.Scope
	pb.Action = m.Action
	pb.Type = m.Type
	pb.ScopeId = m.ScopeID
	pb.ApplicationName = m.ApplicationName
	pb.ApplicationId = m.ApplicationID
	pb.EnvironmentId = m.EnvironmentID
	pb.EnvironmentName = m.EnvironmentName
	pb.EnvironmentResourceId = m.EnvironmentResourceID
	pb.EnvironmentResourceName = m.EnvironmentResourceName
	pb.OrganizationId = m.OrganizationID
	pb.OrganizationName = m.OrganizationName
	pb.ProjectId = m.ProjectID
	pb.ProjectName = m.ProjectName
	pb.TriggeredBy = m.TriggeredBy
	pb.TriggeredByName = m.TriggeredByName
	pb.UpdateTimestamp = m.UpdateTimestamp
	pb.CreateTimestamp = m.CreateTimestamp
	pb.Seen = m.Seen
	pb.Id = m.Id
}

type GetOptions struct {
	SortBy   int
	SortName string
	Limit    int64
	Page     int64
	Query    []Query
}

type Query struct {
	QueryKey   string
	QueryValue string
}

type Event struct {
	ObjectMeta     ObjectMeta     `json:"metadata"`
	InvolvedObject InvolvedObject `json:"involvedObject" `
	Type           string         `json:"type,omitempty" `
	Reason         string         `json:"reason,omitempty"`
	Message        string         `json:"message,omitempty"`
}
type InvolvedObject struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
}

type ObjectMeta struct {
	CreationTimestamp time.Time `json:"creationTimestamp"`
	Name              string    `json:"name"`
	Namespace         string    `json:"namespace"`
}
