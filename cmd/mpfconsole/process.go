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
	"io"
	"os"

	"github.com/chzyer/readline"
	"github.com/pkg/errors"
	"github.com/sfdcsec/meatpistol/pkg/channel"
	"github.com/sfdcsec/pkg/log"
)

func (c *Client) RunProcess(cr string, cw string) error {

	// open channel client
	ch, err := channel.NewDuplexClient(cr, cw, c.ctx, c.chanSvc)
	if err != nil {
		return errors.WithStack(err)
	}
	defer ch.Close()

	// display terminal size
	fd := int(os.Stdin.Fd())
	w, h, _ := readline.GetSize(fd)
	c.console.Printf(">> process %dx%d\n", w, h)

	// detach console and enter raw mode
	c.console.Release()

	// launch stdin goroutine
	go func() {
		log.Debug("ENTER stdin -> pty")
		if _, err := io.Copy(ch, os.Stdin); err != nil {
			log.Debugf("stdin -> pty: %s", err)
		}
		log.Debug("EXIT stdin -> pty")
	}()

	// run stdout stream
	log.Debug("ENTER pty -> stdout")
	if _, err := io.Copy(os.Stdout, ch); err != nil {
		log.Debugf("pty -> stdout: %s", err)
	}
	log.Debug("EXIT pty -> stdout")

	// TODO(ceyx): put fd in non-blocking mode if possible to handle
	// stdin edge case - also perform further testing on stream closing.
	c.console.Recover()

	return nil
}
