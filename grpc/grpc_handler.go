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

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/berrybytes/01cloud-notification/helper"
	st "github.com/berrybytes/01cloud-notification/helper/store"
	pb "github.com/berrybytes/01cloud-notification/proto/notification"
	log "github.com/sirupsen/logrus"
	"google.golang.org/protobuf/types/known/anypb"
)

type Notification struct {
	pb.UnimplementedNotificationServer
	Store st.StoreDefInterface
}

func (n *Notification) Publish(ctx context.Context, req *pb.PostRequest) (*pb.PostResponse, error) {
	log.Infof("got message for publish %v", req.Message)
	if len(req.Message.Body) == 0 || len(req.Message.Type) == 0 || len(req.Message.SendBy) == 0 {
		return &pb.PostResponse{}, errors.New("type, body, sendBy field is missing")
	}
	post := &helper.Message{}
	post.FromGrpc(req.Message)
	queue := helper.NewQueue().GetQueue()
	err := queue.Publish(helper.NotificationData, post)
	if err != nil {
		log.Error(err)
	}
	log.Debug("sent to pubsub")
	m := &pb.Message{}
	post.ToGrpc(m)
	return &pb.PostResponse{Message: m}, nil
}

func (n *Notification) Post(ctx context.Context, req *pb.PostRequest) (*pb.PostResponse, error) {
	log.Infof("got input message %v", req.Message)
	if len(req.Message.Body) == 0 || len(req.Message.Type) == 0 || len(req.Message.SendBy) == 0 {
		return &pb.PostResponse{}, errors.New("type, body, sendBy field is missing")
	}
	post := &helper.Message{}
	post.FromGrpc(req.Message)
	p := n.Store.StoreMessage(*post)
	m := &pb.Message{}
	p.ToGrpc(m)
	return &pb.PostResponse{Message: m}, nil
}

func (n *Notification) Update(ctx context.Context, req *pb.UpdateRequest) (*pb.UpdateResponse, error) {
	log.Infof("got update message %v", req.Message)
	if req.Message.Id == 0 {
		return &pb.UpdateResponse{}, errors.New("id field is missing")
	}
	post := &helper.Message{}
	post.FromGrpc(req.Message)
	err := n.Store.UpdateMessage(post)
	if err != nil {
		return nil, err
	}
	return &pb.UpdateResponse{Message: req.Message}, nil
}

func (n *Notification) Query(ctx context.Context, req *pb.QueryRequest) (*pb.QueryResponse, error) {
	log.Infof("query for user %v", req.User)
	records := n.Store.GetMessages(req)
	messages := make([]*pb.Message, len(records))
	for i, postRecord := range records {
		m := &pb.Message{}
		postRecord.ToGrpc(m)
		messages[i] = m
	}
	return &pb.QueryResponse{Messages: messages}, nil
}

func (n *Notification) Delete(ctx context.Context, req *pb.DeleteRequest) (*pb.DeleteResponse, error) {
	log.Infof("got delete message for %d", req.Id)
	if req.Id == 0 {
		return nil, errors.New("id must not be 0")
	}
	err := n.Store.DeleteMessage(req.Id)
	if err != nil {
		return nil, err
	}
	return &pb.DeleteResponse{Message: &pb.Message{Id: req.Id}}, nil
}

func (n *Notification) MarkAll(ctx context.Context, req *pb.MarkAllRequest) (*pb.MarkAllResponse, error) {
	log.Infof("got mark all message for %d %d", req.User, req.Type)
	if req.Type != 1 {
		return nil, errors.New("request type must be 1 for mark all as read")
	}
	err := n.Store.MarkAllAsRead(req.User)
	if err != nil {
		return nil, err
	}
	return &pb.MarkAllResponse{Success: true}, nil
}

func (n *Notification) SendEmail(ctx context.Context, req *pb.SendEmailRequest) (*pb.SendEmailResponse, error) {
	log.Infof("got email message %v", req.Message)
	err := helper.SendEmail(req.Message.User, req.Message.Subject, req.Message.Body, req.Message.Caption, req.Message.Link)
	if err != nil {
		return nil, err
	}
	return &pb.SendEmailResponse{Success: true}, nil
}

func (n *Notification) StoreActivityLog(ctx context.Context, req *pb.ActivityRequest) (*pb.ActivityResponse, error) {
	log.Infof("got email message %v", req.Message)

	event := helper.GetEvents(req.Message.Namespace, req.Message.Message, req.Message.Type, req.Message.Reason, req.Message.Source)
	err := n.Store.StoreActivityLog(event)
	if err != nil {
		return nil, err
	}
	return &pb.ActivityResponse{}, nil
}

func (n *Notification) GetActivityLog(ctx context.Context, req *pb.GetActivityRequest) (*pb.ActivityResponse, error) {
	log.Infof("got email message %v", req.Message)
	data, err := n.Store.GetActivityLog(req.Message.Namespace, req.Message.ObjectName, uint64(req.Message.Offset), uint64(req.Message.Limit))
	if err != nil {
		return nil, err
	}
	var anyData []*anypb.Any
	bytesData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(bytesData, &anyData)
	return &pb.ActivityResponse{Messages: anyData}, nil
}
