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
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/juju/errors"

	"github.com/sfdcsec/meatpistol/pkg/command"
	"github.com/sfdcsec/meatpistol/pkg/config"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/pkg/log"
	"github.com/sfdcsec/pkg/path"
	"github.com/sfdcsec/pkg/sys"
	"github.com/ttacon/chalk"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

const (
	keepAliveInterval = 3 * time.Second
)

// Meatpistol console client object.
type Client struct {

	// console
	console *Console
	shelled bool

	// stop
	stopOnce sync.Once
	stop     chan bool
	done     chan bool
	reason   string
	sync.Mutex

	// grpc
	ctx     context.Context
	conn    *grpc.ClientConn
	link    mp.Link_KeepAliveClient
	linkSvc mp.LinkClient
	conSvc  mp.ConsoleClient
	chanSvc mp.ChannelClient
}

func NewClient() *Client {

	// init console
	var err error
	histfile := path.JoinDir("history")
	prompt := formatPrompt("", -1)
	console, err := NewConsole(histfile, prompt)
	if err != nil {
		panic(err)
	}

	return &Client{
		console: console,
		stop:    make(chan bool, 0),
		done:    make(chan bool, 1),
	}
}

func (c *Client) Run() error {

	defer func() {
		c.Stop("run() exit")
		log.Debug("client closed")
		<-c.done // c.keepalive
		log.Debug("1/3 goro exit")
		<-c.done // c.keepalive.LinkGoro()
		log.Debug("2/3 goro exit")
		<-c.done // c.console.ReadLoop
		log.Debug("3/3 goro exit")
	}()

	// start console goroutine
	go c.console.Run(c.done)

	// client loop
	for {
		select {
		case <-c.stop:
			log.Debug("loop: stop channel")
			return nil
		case err := <-c.console.Errors:
			log.Errorf("console: %s", errors.ErrorStack(err))
			c.Stop(err.Error())
		case line := <-c.console.Lines:

			// ignore empty commands
			line = strings.TrimSpace(line)
			if line == "" {
				break
			}
			log.Debug("CMD: " + line)

			// invoke command's client side handler
			go func(c *Client, line string) {
				if err := command.T.Invoke(c, line); err != nil && !c.Stopping() {
					c.console.Printf("%s\n", errors.ErrorStack(err))
				}
				//sty := chalk.White.NewStyle().WithTextStyle(chalk.Dim)
				//defer c.console.Printf(sty.Style("<< done. (%s)\n"), line)
			}(c, line)
		}
	}
}

func (c *Client) Stopping() bool {
	select {
	case <-c.stop:
		return true
	default:
		return false
	}
}

func (c *Client) Stop(reason string) {
	c.stopOnce.Do(func() {

		// log shutdown
		log.WithFields(log.Fields{
			"reason": reason,
		}).Debug("Stopping")

		// alert goroutine that client is stopping
		close(c.stop)
		c.reason = reason
		c.console.Printf(farewell())

		// close readline console
		if err := c.console.Close(); err != nil {
			log.Errorf("stop: %s", errors.ErrorStack(err))
		}

		// close grpc connection
		if err := c.conn.Close(); err != nil {
			log.Errorf("stop: %s", errors.ErrorStack(err))
		}
	})
}

func (c *Client) StopReason() string {
	return c.reason
}

func (c *Client) Context() context.Context {
	return c.ctx
}

func (c *Client) Connect(host string, port int) error {

	// connect to server
	addr := fmt.Sprintf("%s:%d", host, port)
	creds := credentials.NewTLS(config.TLS)
	conn, err := grpc.Dial(addr,
		grpc.WithTransportCredentials(creds),
		grpc.WithCompressor(grpc.NewGZIPCompressor()),
		grpc.WithDecompressor(grpc.NewGZIPDecompressor()),
		grpc.WithBlock(),
		grpc.FailOnNonTempDialError(true),
	)
	if err != nil {
		return errors.Trace(err)
	}

	// create grpc clients
	c.conn = conn
	c.linkSvc = mp.NewLinkClient(conn)
	c.chanSvc = mp.NewChannelClient(conn)
	c.conSvc = mp.NewConsoleClient(conn)

	// connect to new meatpistol session
	c.link, err = c.linkSvc.KeepAlive(context.Background())
	if err != nil {
		return err
	}

	u, err := sys.User()
	if err != nil {
		log.Errorf("user: %s", errors.ErrorStack(err))
	}
	h, err := sys.Host()
	if err != nil {
		log.Errorf("host: %s", errors.ErrorStack(err))
	}

	// send session request
	if err = c.link.Send(&mp.LinkMsg{
		M: map[uint32]string{
			mp.UserTag:    u,
			mp.HostTag:    h,
			mp.VersionTag: mp.VersionID(),
		},
	}); err != nil {
		return err
	}

	// recv session response
	r, err := c.link.Recv()
	if err != nil {
		return errors.Trace(err)
	}

	// extract session id from response
	sessionID, ok := r.M[mp.SessionTag]
	if !ok {
		return errors.New("invalid session response")
	}

	// create new context with session ID
	md := metadata.Pairs(mp.SessionKey, sessionID)
	c.ctx = metadata.NewContext(c.link.Context(), md)

	// handle any additional information from the session msg
	if err := c.handleLink(r); err != nil {
		log.Errorf("link: %s", errors.ErrorStack(err))
	}

	// launch keepalive loop
	go c.keepalive()

	// display banner
	c.console.Printf(banner())
	c.console.Printf(chalk.Dim.TextStyle("[!] %s\n\n"), log.File())
	c.console.Printf(quote() + "\n")
	//c.console.Printf(chalk.Dim.TextStyle("[*] authenticated as '%s'\n"),
	//	config.CertificateName)

	return nil
}

// manage client session with server
func (c *Client) keepalive() {

	// notify on exit
	defer func() {
		log.Debug("keepalive loop exit")
		c.done <- true
	}()

	// read and dispatch messages from server
	go func() {
		defer func() {
			log.Debug("keepalive link loop exit")
			c.done <- true
		}()
		for {
			m, err := c.link.Recv()
			if err != nil {
				if !c.Stopping() {
					log.Errorf("keepalive: %s", errors.ErrorStack(err))
					c.Stop(err.Error())
				}
				return
			}
			if err := c.handleLink(m); err != nil {
				log.Errorf("handleLink: %s", errors.ErrorStack(err))
			}
		}
	}()

	// heartbeat loop
	for {
		select {
		case <-c.stop:
			return

		// send heartbeat
		case <-time.After(keepAliveInterval):
			if err := c.link.Send(&mp.LinkMsg{}); err != nil {
				log.Errorf("keepalive: %s", errors.ErrorStack(err))
			}
		}
	}
}

// Generate a new prompt string given a string (blueprint) and int (channel).
func formatPrompt(t string, n int) string {

	// create styles
	prompt := chalk.Red.NewStyle()
	paren := chalk.White.NewStyle()
	num := chalk.Magenta.NewStyle()

	// add basic mpf prompt
	s := prompt.Style("mpf ")

	// add string, if present
	if len(t) > 0 {
		s += t + " "
	}

	// add number, if present
	if n >= 0 {
		s += paren.Style("[") + num.Style(strconv.Itoa(n)) + paren.Style("]") + " "
	}

	// close basic prompt
	s += prompt.Style("» ")
	return s
}
