// Copyright 2017, The Meatpistol Authors. All rights reserved.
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

package api

import (
	"sync"
)

type Key string
type Value interface{}

const (
	K_NULL      Key = ""
	K_ID        Key = "id"
	K_PEM       Key = "pem"
	K_HOST      Key = "host"
	K_PORT      Key = "port"
	K_SLEEP     Key = "sleep"
	K_CONNECTED Key = "connected"
)

// Key/Value store.
type Data struct {
	m map[Key]Value
	sync.Mutex
}

// Create new data store.
func NewDatastore() *Data {
	return &Data{
		m: make(map[Key]Value),
	}
}

// Async-safe getter for Key/Values.
func (d *Data) Get(k Key) (Value, bool) {
	d.Lock()
	defer d.Unlock()
	v, ok := d.m[k]
	return v, ok
}

// Async-safe setter for Key/Values.
func (d *Data) Set(k Key, v Value) {
	d.Lock()
	defer d.Unlock()
	d.m[k] = v
}
