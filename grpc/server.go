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
	"net"
	"os"

	"github.com/berrybytes/01cloud-notification/helper/store"
	pb "github.com/berrybytes/01cloud-notification/proto/notification"
	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func Run() {
	var err error
	err = godotenv.Load()
	if err != nil {
		log.Warnf("Error getting env, not coming through %v", err)
	}
	log.Info("Server is running now")
	lis, err := net.Listen("tcp", "0.0.0.0:"+os.Getenv("GRPC_SERVER_PORT"))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	notification := &Notification{
		Store: store.NewStore().GetStore(),
	}
	pb.RegisterNotificationServer(s, notification)
	reflection.Register(s)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
