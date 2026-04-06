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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/berrybytes/01cloud-notification/helper"
	pb "github.com/berrybytes/01cloud-notification/proto/notification"
	log "github.com/sirupsen/logrus"
)

type Firestore struct {
	Client *Client
}

type Client struct {
	Client *firestore.Client
	mutex  sync.Mutex
}

func (c *Client) StoreMessage(data helper.Message) *helper.Message {
	log.Debugf("\nStoring to data store %v\n", data.Type)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)
	old, _ := c.GetMessage(data.Id)
	if old != nil {
		data.Id = helper.RandInt()
	}
	err := c.Save(cName, data)
	if err != nil {
		log.Error(err)
	}
	return &data

}

func (c *Client) StoreActivityLog(data *helper.Event) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.CollectionEventLog)
	err := c.Save(cName, data)
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}

func (c *Client) GetActivityLog(namespace, objectName string, offset uint64, limit uint64) ([]map[string]interface{}, error) {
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
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.CollectionEventLog)
	data, err := c.GetAllByFilteredParam(cName, orderData)
	if err != nil {
		log.Error("Error fetching next task:", err)
		return nil, err
	}
	return data, nil
}

func (c *Client) GetAllByFilteredParam(cName string, options helper.GetOptions) ([]map[string]interface{}, error) {
	ctx := context.Background()
	fsClient := c.Client
	var query firestore.Query = fsClient.Collection(cName).Query
	for _, singleQuery := range options.Query {
		if len(singleQuery.QueryKey) > 0 && len(singleQuery.QueryValue) > 0 {
			query = query.Where(singleQuery.QueryKey, "==", singleQuery.QueryValue)
		}
	}
	if len(options.SortName) > 0 && (options.SortBy == -1 || options.SortBy == 1) {
		sort := firestore.Desc
		if options.SortBy == 1 {
			sort = firestore.Asc
		}
		query = query.OrderBy(options.SortName, sort)
	}
	if options.Limit > 0 {
		query = query.Limit(int(options.Limit))
	}
	if options.Page > 0 || options.Page == 0 {
		query = query.Offset(int(options.Page) * int(options.Limit))
	}
	datas, err := query.Documents(ctx).GetAll()
	if err != nil {
		log.Error(err)
		return nil, err
	}

	var dataList []map[string]interface{}
	for _, item := range datas {
		dataList = append(dataList, item.Data())
	}
	return dataList, nil

}

func (c *Client) GetMessages(req *pb.QueryRequest) []*helper.Message {
	ctx := context.Background()
	query := c.Client.Collection(fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData))
	qry := query.Where("user", "==", req.User)
	if req.Type != "" {
		qry = qry.Where("type", "==", req.Type)
	}
	if req.Filter == helper.Seen {
		qry = qry.Where("seen", "==", true)
	}
	if req.Filter == helper.Unseen {
		qry = qry.Where("seen", "==", false)
	}
	q := qry.
		OrderBy("create_timestamp", firestore.Desc).
		Offset(int(req.Offset)).Limit(int(req.Limit)).Documents(ctx)
	documents, err := q.GetAll()
	var events []*helper.Message
	if err != nil {
		log.Error(err)
		return events
	}
	for _, doc := range documents {
		jsonbody, err := json.Marshal(doc.Data())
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
func (c *Client) GetMessage(id int64) (*helper.Message, string) {
	ctx := context.Background()
	q := c.Client.Collection(fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)).Where("id", "==", id).Documents(ctx)
	documents, err := q.GetAll()
	if err != nil {
		log.Error(err)
		return &helper.Message{}, ""
	}
	if len(documents) > 0 {
		jsonBody, err := json.Marshal(documents[0].Data())
		if err != nil {
			log.Error(err)
		}
		meta := &helper.Message{}
		if err := json.Unmarshal(jsonBody, meta); err != nil {
			log.Error(err)
		}
		return meta, documents[0].Ref.ID
	}
	return &helper.Message{}, ""

}
func (c *Client) UpdateMessage(data *helper.Message) error {
	log.Debugf("\nUpdating to data store %v\n", data.Type)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	old, id := c.GetMessage(data.Id)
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
	err := c.updateMessageTransaction(c.Client, *old, id)
	if err != nil {
		log.Error(err)
		return err
	}
	return nil

}

func (c *Client) DeleteMessage(id int64) error {
	log.Debugf("Deleting data")
	ctx := context.Background()
	docs, err := c.Client.Collection(fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)).
		Where("id", "==", id).
		Documents(ctx).
		GetAll()
	if err != nil {
		log.Error(err)
		return err
	}
	log.Debugf("%v", docs)
	for _, d := range docs {
		_, err := d.Ref.Delete(ctx)
		if err != nil {
			log.Errorf("%v\n", err)
			return err
		}
	}
	log.Debugf("Successfully Deleted %v", id)
	return nil

}
func (c *Client) MarkAllAsRead(user int64) error {
	ctx := context.Background()
	c.mutex.Lock()
	defer c.mutex.Unlock()
	query := c.Client.Collection(fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)).
		Where("user", "==", user).
		Where("seen", "==", false).
		Documents(ctx)
	documents, err := query.GetAll()
	if err != nil {
		log.Error(err)
		return err
	}
	for _, doc := range documents {
		jsonBody, err := json.Marshal(doc.Data())
		if err != nil {
			log.Debug(err)
			continue
		}
		meta := &helper.Message{}
		if err := json.Unmarshal(jsonBody, meta); err != nil {
			log.Debug(err)
			continue
		}
		err = c.DeleteMessage(meta.Id)
		if err != nil {
			log.Error(err)
		}
		meta.UpdateTimestamp = time.Now().Unix()
		meta.Seen = true
		err = c.createMessageTransaction(c.Client, *meta)
		if err != nil {
			log.Error(err)
		}
	}
	_ = c.CleanupOldData()
	return nil

}

func (c *Client) updateMessageTransaction(fsClient *firestore.Client, data helper.Message, id string) error {
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)
	err := c.Update(cName, id, data)
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}

func (c *Client) createMessageTransaction(fsClient *firestore.Client, data helper.Message) error {
	cName := fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)
	err := c.Save(cName, data)
	if err != nil {
		log.Error(err)
		return err
	}
	return nil

}

func (c *Client) CleanupOldData() error {
	ctx := context.Background()
	query := c.Client.Collection(fmt.Sprintf("%s-%s", os.Getenv("GCLOUD_NAMESPACE"), helper.NotificationData)).
		Where("create_timestamp", "<", time.Now().Unix()-60*60*24*90). // 90 days
		Documents(ctx)
	documents, err := query.GetAll()
	if err != nil {
		log.Error(err)
		return err
	}
	for _, doc := range documents {
		_, err := doc.Ref.Delete(ctx)
		if err != nil {
			log.Debugf("%v\n", err)
			return err
		}
	}
	return nil
}

func NewFirestore() *Client {
	client, err := NewFirestoreClient()
	if err != nil {
		log.Fatalf("Client not initialized: %v", err)
	}
	return &Client{client.Client, sync.Mutex{}}
}
func NewFirestoreClient() (*Client, error) {
	projectID := os.Getenv("GCLOUD_PROJECT")
	gCloudNS := os.Getenv("GCLOUD_NAMESPACE")
	if projectID != "" {
		client, err := firestore.NewClient(context.Background(), projectID)
		if err != nil {
			log.Errorf("Failed to create client: %v", err)
			return nil, err

		}
		log.Println("Initialized firestore project ", projectID, " with namespace ", gCloudNS)
		return &Client{
			Client: client,
		}, nil
	}
	return nil, errors.New("project id not found")
}
func (c *Client) Save(cName string, data interface{}) error {
	ctx := context.Background()
	fsClient := c.Client
	mapData, err := ConvertDataToMap(data)
	if err != nil {
		log.Error(err)
		return err
	}
	_, err = fsClient.Collection(cName).
		NewDoc().Set(ctx, mapData)
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}

func (c *Client) Update(cName, dName string, data interface{}) error {
	ctx := context.Background()
	fsClient := c.Client
	mapData, err := ConvertDataToMap(data)
	if err != nil {
		log.Error(err)
		return err
	}
	_, err = fsClient.Collection(cName).
		Doc(dName).Set(ctx, mapData, firestore.MergeAll)
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}

func ConvertDataToMap(data interface{}) (map[string]interface{}, error) {
	var res map[string]interface{}
	dataByte, _ := json.Marshal(data)
	if err := json.Unmarshal(dataByte, &res); err != nil {
		return nil, errors.New("can't convert interface{} to map")
	}
	return res, nil
}

func (c *Client) CloseFirestoreClient() {
	err := c.Client.Close()
	if err != nil {
		log.Printf("Could not close firestore Client: %v", err)
	}
	log.Printf("firestore Client closed")
}
