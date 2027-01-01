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
	"log"
	"os"
	"sync"
	"time"

	"github.com/berrybytes/01cloud-notification/helper"
	pb "github.com/berrybytes/01cloud-notification/proto/notification"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var mongoClient *mongo.Client
var mongoDB string
var mutex sync.Mutex

func MongoDBClient() *mongo.Client {
	if mongoClient == nil {
		mongoClient = mongodbClient()
	}
	return mongoClient
}

func mongodbClient() *mongo.Client {
	mongoURL := os.Getenv("MONGO_URL")
	mongoDB = os.Getenv("MONGO_DB")
	mutex = sync.Mutex{}
	if mongoURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		serverAPIOptions := options.ServerAPI(options.ServerAPIVersion1)
		clientOptions := options.Client().
			ApplyURI(mongoURL).
			SetServerAPIOptions(serverAPIOptions)
		client, err := mongo.Connect(ctx, clientOptions)
		if err != nil {
			log.Fatalf("Failed to create mongo client: %v", err)
		}
		log.Println("Initialized mongodb project   with url ", mongoURL)
		return client
	}
	log.Fatal("mongo url not found")
	return nil
}

func GetMessage(cName string, id int64) (map[string]interface{}, error) {
	collection := GetCollection(mongoDB, cName)
	filter := bson.D{{Key: "id", Value: id}}
	var result map[string]interface{}
	err := collection.FindOne(context.TODO(), filter).Decode(&result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func GetMessages(cName string, req *pb.QueryRequest) ([]map[string]interface{}, error) {
	collection := GetCollection(mongoDB, cName)
	findOptions := options.Find().SetLimit(req.Limit).SetSkip(req.Offset).SetSort(bson.D{{Key: "create_timestamp", Value: -1}})
	var filter bson.D
	filter = append(filter, bson.E{Key: "user", Value: req.User})

	if req.Type != "" {
		filter = append(filter, bson.E{Key: "type", Value: req.Type})
	}
	if req.Filter == helper.Seen {
		filter = append(filter, bson.E{Key: "seen", Value: true})
	}
	if req.Filter == helper.Unseen {
		filter = append(filter, bson.E{Key: "seen", Value: false})
	}
	var results []map[string]interface{}
	cur, err := collection.Find(context.TODO(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cur.Close(context.TODO()) }()
	for cur.Next(context.TODO()) {
		var elem map[string]interface{}
		err := cur.Decode(&elem)
		if err != nil {
			log.Fatal(err)
		}
		results = append(results, elem)
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func CreateData(cName string, data interface{}) error {
	mutex.Lock()
	defer mutex.Unlock()
	var res map[string]interface{}
	dataByte, _ := json.Marshal(data)
	if err := json.Unmarshal(dataByte, &res); err != nil {
		return errors.New("can't convert interface{} to map")
	}
	collection := GetCollection(mongoDB, cName)
	insertResult, err := collection.InsertOne(context.TODO(), res)
	if err != nil {
		return err
	}
	log.Println("Inserted a single document: ", insertResult.InsertedID)
	return nil
}

func UpdateData(cName string, data interface{}) error {
	mutex.Lock()
	defer mutex.Unlock()
	collection := GetCollection(mongoDB, cName)
	var res helper.Message
	dataByte, _ := json.Marshal(data)
	if err := json.Unmarshal(dataByte, &res); err != nil {
		return errors.New("can't convert interface{} to map")
	}
	filter := bson.D{{Key: "id", Value: res.Id}}
	update := bson.D{
		{Key: "$set", Value: res},
	}
	_, err := collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		return err
	}
	return nil
}
func MarkAsRead(cName string, user int64) ([]map[string]interface{}, error) {
	collection := GetCollection(mongoDB, cName)
	findOptions := options.Find()
	var filter bson.D
	filter = append(filter, bson.E{Key: "user", Value: user})
	filter = append(filter, bson.E{Key: "seen", Value: false})
	var results []map[string]interface{}
	cur, err := collection.Find(context.TODO(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cur.Close(context.TODO()) }()
	for cur.Next(context.TODO()) {
		var elem map[string]interface{}
		err := cur.Decode(&elem)
		if err != nil {
			log.Fatal(err)
		}
		results = append(results, elem)
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}
	return results, nil
}
func DeleteData(cName string, id int64) error {
	mutex.Lock()
	defer mutex.Unlock()
	collection := GetCollection(mongoDB, cName)
	filter := bson.D{{Key: "id", Value: id}}
	_, err := collection.DeleteMany(context.TODO(), filter)
	if err != nil {
		return err
	}
	return nil
}

func CleanupOldData(cName string) error {
	mutex.Lock()
	defer mutex.Unlock()
	collection := GetCollection(mongoDB, cName)
	filter := bson.M{"create_timestamp": bson.M{"$lt": time.Now().Unix() - 60*60*24*90}}
	_, err := collection.DeleteMany(context.TODO(), filter)
	if err != nil {
		return err
	}
	return nil
}

func GetFilteredData(cName string, opt helper.GetOptions) ([]map[string]interface{}, error) {
	collection := GetCollection(mongoDB, cName)
	findOptions := options.Find()
	var filter bson.D
	if opt.Limit > 0 {
		findOptions = findOptions.SetLimit(opt.Limit)
	}
	if opt.Page > 0 {
		findOptions = findOptions.SetSkip(opt.Limit * opt.Page)
	}

	if len(opt.SortName) > 0 && (opt.SortBy == -1 || opt.SortBy == 1) {
		findOptions = findOptions.SetSort(bson.D{{Key: opt.SortName, Value: opt.SortBy}})
	}
	for _, query := range opt.Query {
		filter = append(filter, bson.E{Key: query.QueryKey, Value: query.QueryValue})
	}
	var results []map[string]interface{}
	cur, err := collection.Find(context.TODO(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cur.Close(context.TODO()) }()
	for cur.Next(context.TODO()) {
		var elem map[string]interface{}
		err := cur.Decode(&elem)
		if err != nil {
			log.Fatal(err)
		}
		results = append(results, elem)
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func GetCollection(dbName, cName string) *mongo.Collection {
	return mongoClient.Database(dbName).Collection(cName)
}
