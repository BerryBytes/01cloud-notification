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
	"math/rand"
	"time"
)

func RandInt() int64 {
	rand.New(rand.NewSource(time.Now().UnixNano()))
	min, max := 100000000000000, 999999999999999
	return int64(min + rand.Intn(max-min))
}

func GetEvents(namespace, message, typ, reason, source string) *Event {
	event := Event{
		ObjectMeta: ObjectMeta{
			CreationTimestamp: time.Now(),
			Name:              namespace,
			Namespace:         namespace,
		},
		InvolvedObject: InvolvedObject{
			Kind:      source,
			Namespace: namespace,
			Name:      namespace,
		},
		Message: message,
		Type:    typ,
		Reason:  reason,
	}
	return &event
}
