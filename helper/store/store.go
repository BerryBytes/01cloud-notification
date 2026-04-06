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
	"os"

	"github.com/berrybytes/01cloud-notification/helper"
	pb "github.com/berrybytes/01cloud-notification/proto/notification"
)

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

type StoreInterface interface {
	GetStore() StoreDefInterface
}
type StoreDefInterface interface {
	StoreMessage(data helper.Message) *helper.Message
	GetMessages(req *pb.QueryRequest) []*helper.Message
	GetMessage(id int64) (*helper.Message, string)
	UpdateMessage(data *helper.Message) error
	DeleteMessage(id int64) error
	MarkAllAsRead(user int64) error
	StoreActivityLog(data *helper.Event) error
	GetActivityLog(namespace, objectName string, offset uint64, limit uint64) ([]map[string]interface{}, error)
}

func isFirestore() bool {
	return os.Getenv("STORE_TYPE") == "" || os.Getenv("STORE_TYPE") == "firestore"
}
func isMongodb() bool {
	return os.Getenv("STORE_TYPE") == "mongo"
}

func (c *Store) GetStore() StoreDefInterface {
	if isFirestore() {
		return NewFirestore()
	}
	if isMongodb() {
		return NewMongo()
	}
	return nil
}
