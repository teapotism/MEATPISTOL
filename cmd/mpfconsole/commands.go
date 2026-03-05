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
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	humanize "github.com/dustin/go-humanize"
	"github.com/juju/errors"
	"github.com/sfdcsec/meatpistol/pkg/channel"
	"github.com/sfdcsec/meatpistol/pkg/command"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/pkg/log"
	"github.com/sfdcsec/pkg/path"
	"github.com/ttacon/chalk"
)

// single dynamic tab completion result
type cacheItem struct {
	lines []string
	ts    time.Time
}

// dynamic tab completion cache
var (
	cache    = make(map[string]cacheItem)
	cacheTTL = time.Second * 60
)

// flush a particular result (if we know it's updated)
func cacheFlush(s string) {
	cache[s] = cacheItem{}
}
func cacheFlushAll() {
	cache = make(map[string]cacheItem)
}

// Default dynamic tab completer -> query server for results.
func remoteFallback(k string) func(string) []string {
	return func(s string) []string {

		// have we got this result cached locally?
		i, ok := cache[k]
		if !ok {

			// nop, fetch from server
			r, err := client.conSvc.Query(client.ctx, &mp.ConsoleMsg{
				S: k,
			})
			if err != nil {
				log.Errorf("query: %s", err)
				return nil
			}

			// populate cache
			i = cacheItem{
				lines: r.Lines,
				ts:    time.Now(),
			}
			cache[k] = i
		}

		return i.lines
	}
}

// Default command handler -> send raw input to server.
func handle(c *Client, s string) error {
	_, err := c.conSvc.Handle(c.ctx, &mp.ConsoleMsg{
		S: s,
	})
	return err
}

// Register client-side command handlers. Most of this is handled
// at the server, so these are the special case commands requiring
// only client action, or modification of input before sending.
func RegisterCommands() error {

	// set defaults
	T := command.T
	T.DynamicFallback(remoteFallback)
	T.Handler(command.Default, func(i interface{}, args command.Args) error {
		c := i.(*Client)
		raw := args[command.RawInput]
		if err := handle(c, raw); err != nil {
			// TODO: update this hack to mute EOF errors
			if !strings.Contains(err.Error(), "EOF") {
				return errors.Trace(err)
			}
		}
		return nil
	})

	// clear the console
	T.Handler("con.clear", func(i interface{}, args command.Args) error {
		c := i.(*Client)
		c.console.Clear()
		return nil
	})

	// flush the client cache
	T.Handler("con.flush", func(i interface{}, args command.Args) error {
		cacheFlushAll()
		return nil
	})

	// close client console connection
	T.Handler("con.exit", func(i interface{}, args command.Args) error {
		c := i.(*Client)
		c.Stop("console exit")
		return nil
	})

	// send three ping commands to server with current timestamp
	T.Handler("con.ping", func(i interface{}, args command.Args) error {
		c := i.(*Client)
		for i := 0; i < 3; i++ {
			ts := time.Now().UTC().Format(time.RFC3339Nano)
			if err := handle(c, fmt.Sprintf("ping %s", ts)); err != nil {
				return err
			}
			time.Sleep(time.Second)
		}
		return nil
	})

	// download [name]:streams
	T.Handler("stream.download", func(i interface{}, args command.Args) error {
		c := i.(*Client)
		name := args["name"]

		// TODO: convert name to reference id here
		return errors.New("not implemented, needs to be updated")

		// open channel client
		ch, err := channel.NewDuplexClient("", name, c.ctx, c.chanSvc)
		defer ch.Close()

		// adjust name so it's suitable as a filename
		name = strings.Replace(name, string(os.PathSeparator), "+", -1)

		// open file for writing
		filename := path.Join(mp.ChannelPath, name)
		f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
		if err != nil {
			return err
		}

		// perform transfer
		start := time.Now()
		n, err := io.Copy(f, ch)
		if err != nil {
			return err
		}

		// close file
		if err := f.Close(); err != nil {
			return err
		}

		duration := time.Since(start)
		rate := float64(n) / duration.Seconds()

		style := chalk.White.NewStyle().WithTextStyle(chalk.Dim)
		c.console.Printf("%s - %s (%s/sec)\n",
			style.Style(filename),
			humanize.Bytes(uint64(n)),
			humanize.Bytes(uint64(rate)),
		)
		return nil
	})

	// run process handler
	T.Handler("implant.process", func(i interface{}, args command.Args) error {
		c := i.(*Client)

		// request process
		raw := args[command.RawInput]
		r, err := c.conSvc.Handle(c.ctx, &mp.ConsoleMsg{
			S: raw,
		})
		if err != nil {
			return err
		}

		// run process with stream ID's
		if err := c.RunProcess(
			r.M[mp.ChannelReadTag],
			r.M[mp.ChannelWriteTag],
		); err != nil {
			return err
		}

		return nil
	})

	return nil
}
