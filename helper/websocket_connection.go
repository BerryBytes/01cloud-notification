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
	log "github.com/sirupsen/logrus"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

func WebsocketConn(env string) (*websocket.Conn, *sync.Mutex) {
	url := os.Getenv("WS_SERVER") + "/ws-server?room=" + env + "&token=" + os.Getenv("WS_SECRET")
	log.Infof("connecting to %s", url)

	var c *websocket.Conn
	var err error
	// Output: Retry for 3 times if failed
	for i := 1; i <= 3; i++ {
		c, _, err = websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			if i == 3 {
				log.Fatalf("Error in Websocket connection \n err ====> %v", err)
			}
			log.Printf("Retrying Websocket connection = %v", i)
			time.Sleep(3 * time.Second)
		} else {
			break
		}
	}
	mutex := &sync.Mutex{}
	return c, mutex
}

func CloseWebsocketConn(conn *websocket.Conn) {
	err := conn.Close()
	if err != nil {
		log.Fatal(err)
	}
	log.Info("Websocket Closed")
}
