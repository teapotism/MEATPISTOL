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

package main

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"math/rand"
	"os"
	"strconv"
	"time"

	"github.com/pkg/errors"
	"github.com/sfdcsec/meatpistol/modules/api/golang"
	"github.com/sfdcsec/meatpistol/pkg/channel"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"

	// <meatpistol:import>
	// </meatpistol:import>

	"google.golang.org/grpc/grpclog"
)

// <meatpistol:cfg>

var (
	DEBUG      = "true"
	IMPLANT_ID = ""
)

// </meatpistol:cfg>

// Golang Core API Implementation.
type Core struct {
	stop chan bool
	ctx  context.Context
	api.Eventer
	api.Storer
}

// Create new core.
func NewCore(ctx context.Context) *Core {
	return &Core{
		ctx:     ctx,
		Eventer: api.NewEvents(ctx),
		Storer:  api.NewDatastore(),
	}
}

func (c *Core) Stop() error {
	if c.Running() {
		close(c.stop)
	}
	return nil
}

func (c *Core) Running() bool {
	select {
	case <-c.stop:
		return false
	default:
		return true
	}
}

func (c *Core) After(d time.Duration, fn api.Function) {
	<-time.After(d)
	fn(nil)
}

func (c *Core) Every(d time.Duration, fn api.Function) {
	<-time.After(d)
	fn(nil)
}

func main() {

	// seed prng
	rand.Seed(time.Now().UnixNano())

	// set logging mode
	if DEBUG == "false" {
		log.SetOutput(ioutil.Discard)
	} else {
		grpclog.SetLogger(log.New(os.Stderr, "", 0))
	}

	// set api core
	core := NewCore(context.Background())
	api.Core = core

	// <meatpistol:data>
	core.Set(api.K_SLEEP, 3)
	// </meatpistol:data>

	// <meatpistol:register>
	// </meatpistol:register>

	core.Handle(mp.CmdSleep, core.Sleep)

	for core.Running() {

		// connect
		if err := core.Signal(mp.CmdConnect); err != nil {
			log.Fatal(err)
		}

		// sleep
		delay, _ := core.Get(api.K_SLEEP)
		time.Sleep(time.Second * time.Duration(delay.(int)))
		api.Core.Set(api.K_SLEEP, 3)
	}
}

func (c *Core) Attach(r, w string) (channel.Channel, error) {
	var ch channel.Channel
	fmt.Printf("[attach] r:%s w:%s\n", r, w)
	if err := c.Signal(mp.CmdChannelAttach, &ch, r, w); err != nil {
		return nil, errors.Wrap(err, "signal-attach")
	}
	return ch, nil
}

func (c *Core) Sleep(ctx context.Context, args ...interface{}) error {
	m := args[0].(map[uint32]string)
	n, _ := strconv.Atoi(m[mp.DurationTag])
	api.Core.Set(api.K_SLEEP, n)
	if err := c.Signal(mp.CmdDisconnect); err != nil {
		return err
	}
	return nil
}
