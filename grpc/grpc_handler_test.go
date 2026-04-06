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

package grpc

// import (
// 	"context"
// 	"errors"
// 	"github.com/berrybytes/01cloud-notification/helper"
// 	pb "github.com/berrybytes/01cloud-notification/proto/notification"
// 	"github.com/joho/godotenv"
// 	log "github.com/sirupsen/logrus"
// 	"reflect"
// 	"testing"
// )

// type FirestoreMock struct {
// 	fData []*helper.Message
// }

// func (t FirestoreMock) MarkAllAsRead(user int64) error {
// 	panic("implement me")
// }

// func (t FirestoreMock) GetMessages(req *pb.QueryRequest) []*helper.Message {
// 	log.Debug("GetMessages")
// 	if req.User == 1 {
// 		return []*helper.Message{{Body: "Hello", SendBy: "user1", Type: "type1", User: 1}}
// 	}
// 	d := []*helper.Message{}
// 	for _, s := range t.fData {
// 		if s.User == req.User {
// 			d = append(d, s)
// 		}
// 	}
// 	return d
// }

// func (t FirestoreMock) GetMessage(id int64) *helper.Message {
// 	log.Debug("GetMessage")

// 	return &helper.Message{Id: id}
// }

// func (t FirestoreMock) UpdateMessage(data *helper.Message) error {
// 	log.Debug("UpdateMessage")
// 	return nil
// }

// func (t FirestoreMock) DeleteMessage(id int64) error {
// 	log.Debug("DeleteMessage")
// 	if id == 2 {
// 		return errors.New("not found")
// 	}
// 	return nil
// }

// func (t FirestoreMock) CreateFirestoreClient() {
// 	log.Debug("firestore client created")
// 	t.fData = []*helper.Message{}
// }

// func (t FirestoreMock) CloseFirestoreClient() {
// 	log.Debug("firestore closed")
// }

// func (t FirestoreMock) StoreMessage(data *helper.Message) *helper.Message {
// 	log.Debugf("data stored %v", data)
// 	t.fData = append(t.fData, data)
// 	return data
// }

// func TestNotification_Post(t *testing.T) {
// 	type fields struct {
// 		UnimplementedNotificationServer pb.UnimplementedNotificationServer
// 		Firestore                       helper.Interface
// 	}
// 	type args struct {
// 		ctx context.Context
// 		req *pb.PostRequest
// 	}
// 	var firemock helper.Interface = &FirestoreMock{}
// 	firemock.CreateFirestoreClient()

// 	tests := []struct {
// 		name       string
// 		fields     fields
// 		args       args
// 		want       *pb.PostResponse
// 		errMessage error
// 		wantErr    bool
// 	}{
// 		{
// 			name:   "test1",
// 			fields: fields{UnimplementedNotificationServer: pb.UnimplementedNotificationServer{}, Firestore: firemock},
// 			args: args{req: &pb.PostRequest{
// 				Message: &pb.Message{Body: "Hello", SendBy: "user1", Type: "type1", User: 1},
// 			}, ctx: context.Background()},
// 			want:    &pb.PostResponse{Message: &pb.Message{Body: "Hello", SendBy: "user1", Type: "type1", User: 1}},
// 			wantErr: false,
// 		},
// 		{
// 			name:   "test2",
// 			fields: fields{UnimplementedNotificationServer: pb.UnimplementedNotificationServer{}, Firestore: firemock},
// 			args: args{req: &pb.PostRequest{
// 				Message: &pb.Message{Body: "hi"},
// 			}, ctx: context.Background()},
// 			want:       nil,
// 			errMessage: errors.New("type, body, sendBy field is missing"),
// 			wantErr:    true,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			n := &Notification{
// 				UnimplementedNotificationServer: tt.fields.UnimplementedNotificationServer,
// 				Firestore:                       firemock,
// 			}
// 			got, err := n.Post(tt.args.ctx, tt.args.req)
// 			if (err != nil) != tt.wantErr {
// 				t.Errorf("Post() error = %v, wantErr %v", err, tt.wantErr)
// 				return
// 			}
// 			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("Post() got = %v, want %v", got, tt.want)
// 				return
// 			}
// 			if !reflect.DeepEqual(err, tt.errMessage) {
// 				t.Errorf("Post() got = %v, want %v", err, tt.errMessage)
// 				return
// 			}
// 		})
// 	}
// }

// func TestNotification_Update(t *testing.T) {
// 	type fields struct {
// 		UnimplementedNotificationServer pb.UnimplementedNotificationServer
// 		Firestore                       helper.Interface
// 	}
// 	type args struct {
// 		ctx context.Context
// 		req *pb.UpdateRequest
// 	}
// 	var firemock helper.Interface = &FirestoreMock{}
// 	firemock.CreateFirestoreClient()

// 	tests := []struct {
// 		name       string
// 		fields     fields
// 		args       args
// 		want       *pb.UpdateResponse
// 		errMessage error
// 		wantErr    bool
// 	}{
// 		{
// 			name:   "test1",
// 			fields: fields{UnimplementedNotificationServer: pb.UnimplementedNotificationServer{}, Firestore: firemock},
// 			args: args{req: &pb.UpdateRequest{
// 				Message: &pb.Message{Body: "Hello", SendBy: "user1", Type: "type1", User: 1, Id:5},
// 			}, ctx: context.Background()},
// 			want:    &pb.UpdateResponse{Message: &pb.Message{Body: "Hello", SendBy: "user1", Type: "type1", User: 1, Id:5}},
// 			wantErr: false,
// 		},
// 		{
// 			name:   "test2",
// 			fields: fields{UnimplementedNotificationServer: pb.UnimplementedNotificationServer{}, Firestore: firemock},
// 			args: args{req: &pb.UpdateRequest{
// 				Message: &pb.Message{Body: "hi"},
// 			}, ctx: context.Background()},
// 			want:       nil,
// 			errMessage: errors.New("id field is missing"),
// 			wantErr:    true,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			n := &Notification{
// 				UnimplementedNotificationServer: tt.fields.UnimplementedNotificationServer,
// 				Firestore:                       firemock,
// 			}
// 			got, err := n.Update(tt.args.ctx, tt.args.req)
// 			if (err != nil) != tt.wantErr {
// 				t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
// 				return
// 			}
// 			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("Update() got = %v, want %v", got, tt.want)
// 				return
// 			}
// 			if !reflect.DeepEqual(err, tt.errMessage) {
// 				t.Errorf("Update() got = %v, want %v", err, tt.errMessage)
// 				return
// 			}
// 		})
// 	}
// }

// func TestNotification_Query(t *testing.T) {
// 	type fields struct {
// 		UnimplementedNotificationServer pb.UnimplementedNotificationServer
// 		Firestore                       helper.Interface
// 	}
// 	type args struct {
// 		ctx context.Context
// 		req *pb.QueryRequest
// 	}
// 	var firemock helper.Interface = &FirestoreMock{}
// 	firemock.CreateFirestoreClient()

// 	tests := []struct {
// 		name       string
// 		fields     fields
// 		args       args
// 		want       *pb.QueryResponse
// 		errMessage error
// 		wantErr    bool
// 	}{
// 		{
// 			name:   "test1",
// 			fields: fields{UnimplementedNotificationServer: pb.UnimplementedNotificationServer{}, Firestore: firemock},
// 			args: args{req: &pb.QueryRequest{
// 				User: 1,
// 			}, ctx: context.Background()},
// 			want:    &pb.QueryResponse{Messages: []*pb.Message{{Body: "Hello", SendBy: "user1", Type: "type1", User: 1}}},
// 			wantErr: false,
// 		},
// 		{
// 			name:   "test2",
// 			fields: fields{UnimplementedNotificationServer: pb.UnimplementedNotificationServer{}, Firestore: firemock},
// 			args: args{req: &pb.QueryRequest{
// 				User: 2,
// 			}, ctx: context.Background()},
// 			want:    &pb.QueryResponse{Messages: []*pb.Message{}},
// 			wantErr: false,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			n := &Notification{
// 				UnimplementedNotificationServer: tt.fields.UnimplementedNotificationServer,
// 				Firestore:                       firemock,
// 			}
// 			got, err := n.Query(tt.args.ctx, tt.args.req)
// 			if (err != nil) != tt.wantErr {
// 				t.Errorf("Query() error = %v, wantErr %v", err, tt.wantErr)
// 				return
// 			}
// 			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("Query() got = %v, want %v", got, tt.want)
// 				return
// 			}
// 			if !reflect.DeepEqual(err, tt.errMessage) {
// 				t.Errorf("Query() got = %v, want %v", err, tt.errMessage)
// 				return
// 			}
// 		})
// 	}
// }

// func TestNotification_Delete(t *testing.T) {
// 	type fields struct {
// 		UnimplementedNotificationServer pb.UnimplementedNotificationServer
// 		Firestore                       helper.Interface
// 	}
// 	type args struct {
// 		ctx context.Context
// 		req *pb.DeleteRequest
// 	}
// 	var firemock helper.Interface = &FirestoreMock{}
// 	firemock.CreateFirestoreClient()
// 	firemock.StoreMessage(&helper.Message{Id: 1})
// 	tests := []struct {
// 		name       string
// 		fields     fields
// 		args       args
// 		want       *pb.DeleteResponse
// 		errMessage error
// 		wantErr    bool
// 	}{
// 		{
// 			name:   "test0",
// 			fields: fields{UnimplementedNotificationServer: pb.UnimplementedNotificationServer{}, Firestore: firemock},
// 			args: args{req: &pb.DeleteRequest{
// 				Id: 0,
// 			}, ctx: context.Background()},
// 			want:    nil,
// 			errMessage: errors.New("id must not be 0"),
// 			wantErr: true,
// 		},
// 		{
// 			name:   "test1",
// 			fields: fields{UnimplementedNotificationServer: pb.UnimplementedNotificationServer{}, Firestore: firemock},
// 			args: args{req: &pb.DeleteRequest{
// 				Id: 1,
// 			}, ctx: context.Background()},
// 			want:    &pb.DeleteResponse{Message: &pb.Message{Id: 1}},
// 			wantErr: false,
// 		},
// 		{
// 			name:   "test2",
// 			fields: fields{UnimplementedNotificationServer: pb.UnimplementedNotificationServer{}, Firestore: firemock},
// 			args: args{req: &pb.DeleteRequest{
// 				Id: 2,
// 			}, ctx: context.Background()},
// 			want:       nil,
// 			errMessage: errors.New("not found"),
// 			wantErr:    true,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			n := &Notification{
// 				UnimplementedNotificationServer: tt.fields.UnimplementedNotificationServer,
// 				Firestore:                       firemock,
// 			}
// 			got, err := n.Delete(tt.args.ctx, tt.args.req)
// 			if (err != nil) != tt.wantErr {
// 				t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
// 				return
// 			}
// 			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("Delete() got = %v, want %v", got, tt.want)
// 				return
// 			}
// 			if !reflect.DeepEqual(err, tt.errMessage) {
// 				t.Errorf("Delete() got = %v, want %v", err, tt.errMessage)
// 				return
// 			}
// 		})
// 	}
// }

// func TestNotification_Publish(t *testing.T) {
// 	var err error
// 	err = godotenv.Load("../.env")
// 	if err != nil {
// 		log.Fatalf("Error getting env, not coming through %v", err)
// 	}
// 	type fields struct {
// 		UnimplementedNotificationServer pb.UnimplementedNotificationServer
// 		Firestore                       helper.Interface
// 	}
// 	type args struct {
// 		ctx context.Context
// 		req *pb.PostRequest
// 	}
// 	var firemock helper.Interface = &FirestoreMock{}
// 	firemock.CreateFirestoreClient()
// 	tests := []struct {
// 		name       string
// 		fields     fields
// 		args       args
// 		want       *pb.PostResponse
// 		errMessage error
// 		wantErr    bool
// 	}{

// 		{
// 			name:   "test1",
// 			fields: fields{UnimplementedNotificationServer: pb.UnimplementedNotificationServer{}, Firestore: firemock},
// 			args: args{req: &pb.PostRequest{
// 				Message: &pb.Message{Body: "Hello", SendBy: "user1", Type: "type1", User: 1},
// 			}, ctx: context.Background()},
// 			want:    &pb.PostResponse{Message: &pb.Message{Body: "Hello", SendBy: "user1", Type: "type1", User: 1}},
// 			wantErr: false,
// 		},
// 		{
// 			name:   "test2",
// 			fields: fields{UnimplementedNotificationServer: pb.UnimplementedNotificationServer{}, Firestore: firemock},
// 			args: args{req: &pb.PostRequest{
// 				Message: &pb.Message{},
// 			}, ctx: context.Background()},
// 			want:       nil,
// 			errMessage: errors.New("type, body, sendBy field is missing"),
// 			wantErr:    true,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			n := &Notification{
// 				UnimplementedNotificationServer: tt.fields.UnimplementedNotificationServer,
// 				Firestore:                       firemock,
// 			}
// 			got, err := n.Publish(tt.args.ctx, tt.args.req)
// 			if (err != nil) != tt.wantErr {
// 				t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
// 				return
// 			}
// 			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("Delete() got = %v, want %v", got, tt.want)
// 				return
// 			}
// 			if !reflect.DeepEqual(err, tt.errMessage) {
// 				t.Errorf("Delete() got = %v, want %v", err, tt.errMessage)
// 				return
// 			}
// 		})
// 	}
// }
