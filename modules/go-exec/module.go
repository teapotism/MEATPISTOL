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

package go_exec

import (
	"context"
	"errors"
	"io"
	"log"
	"os/exec"

	"github.com/kr/pty"
	"github.com/sfdcsec/meatpistol/modules/api/golang"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/pkg/std"
	"github.com/sfdcsec/pkg/sys"
)

func Register() error {
	c := api.Core

	c.Handle(mp.CmdExecute,
		func(ctx context.Context, args ...interface{}) error {
			m := args[0].(map[uint32]string)

			// open transfer stream
			rRef := m[mp.ChannelReadTag]
			wRef := m[mp.ChannelWriteTag]
			log.Printf("EXECUTE\nr: %s\nw: %s\n", rRef, wRef)
			ch, err := api.Core.Attach(rRef, wRef)
			if err != nil {
				return err
			}
			defer ch.Close()

			// execute process
			cmd := m[mp.ProcessTag]
			if cmd == "" {
				sh, err := sys.DefaultShell()
				if err != nil {
					return err
				}
				cmd = sh
			}

			// setup reader/writer
			w := ch
			r := ch
			if rRef == "" {
				r = nil
			}

			// run process
			log.Printf("cmd: '%s'\n", cmd)
			if err := execute(cmd, r, w); err != nil {
				return err
			}

			return nil
		},
	)

	return nil
}

func execute(cmd string, r io.Reader, w io.Writer) error {

	if w == nil {
		return errors.New("null writer")
	}

	// these don't all need to be pty (option?)
	args := std.QuoteFields(cmd)
	proc := exec.Command(args[0], args[1:]...)
	pty, err := pty.Start(proc)
	if err != nil {
		return err
	}

	if r != nil {
		go func() { // read stream -> write stdin
			if _, err := io.Copy(pty, r); err != nil {
				log.Printf("%s\n", err)
			}
		}()
	}

	// read stdout -> write stream
	if _, err := io.Copy(w, pty); err != nil {
		return err
	}

	return nil
}
