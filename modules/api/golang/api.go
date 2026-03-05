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
	"time"

	"github.com/sfdcsec/meatpistol/pkg/channel"
)

// TODO:
// - persist data using mule
// - https://github.com/cavaliercoder/grab

// Global core instance.
var Core CoreAPI

// Core Datastore API.
// This can be used to store data to be shared between modules.
type Storer interface {
	Get(k Key) (Value, bool)
	Set(k Key, v Value)
}

// Core Events API.
// Modules inform the core about the commands they're able to handle.
// 'Call' wraps 'Pub' but returns an error if event not handled.
type Eventer interface {
	Handle(e uint32, fn Function) error
	Signal(e uint32, args ...interface{}) error
}

// Core Scheduler API.
type Scheduler interface {
	After(d time.Duration, fn Function)
	Every(d time.Duration, fn Function)
}

// Core Channel API.
// Used to communicate externally with meatpistol network via Channel RPC.
// The 'r' and 'w' reference will usually be provided by the command args.
// If one isn't required supply an empty string and it will be ignored.
type Communicator interface {
	Attach(r, w string) (channel.Channel, error)
}

// Golang Core API for meatpistol modules.
// This provides an interface for communication between the core and modules.
type CoreAPI interface {

	// Core Built-in API.
	Stop() error
	Running() bool

	// Embeds
	Storer
	Eventer
	Scheduler
	Communicator
}
