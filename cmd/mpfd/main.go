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
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/juju/errors"

	"github.com/sfdcsec/meatpistol/pkg/channel"
	"github.com/sfdcsec/meatpistol/pkg/config"
	"github.com/sfdcsec/meatpistol/pkg/db"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/meatpistol/pkg/models"
	"github.com/sfdcsec/pkg/log"
	"github.com/sfdcsec/pkg/path"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/reflection"
)

// server errors
var (
	errInterrupt = errors.New("SIGINT interrupt program")
)

// server globals
var (
	addr      = ":8443"
	upn       models.UPN
	gs        *grpc.Server
	stopOnce  sync.Once
	startTime time.Time
	wipeDB    bool
)

// Meatpistol Daemon (mpfd)
func main() {
	startTime = time.Now()

	// parse flags
	flag.BoolVar(&wipeDB, "createdb", false, "recreates db, destroying previous data")
	flag.Parse()

	// display version if required
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Fprintf(os.Stderr, mp.Version())
		return
	}

	// initialise meatpistol sub-systems
	if err := config.Init(config.Options{
		IdentityFile: "mpfd.pem",
		Verbose:      true,
		LoadConfig:   true,
		LoadDatabase: true,
		LoadCommands: true,
		LoadModules:  true,
		LoadCloud:    true,
		LoadNames:    true,
		LoadPKI:      true,
		LoadNetwork:  true,
		LoadLog:      true,
		DatabaseWipe: wipeDB,
	}); err != nil {
		log.Error("init: " + errors.ErrorStack(err))
		return
	}

	// init channel manager
	chanDir, err := channel.NewLocalDirectory("fs", path.Get(mp.ChannelPath))
	if err != nil {
		log.Errorf("channelDir: %s", err)
		return
	}
	channel.M = channel.NewManager(db.DB, chanDir)

	// start queue workers
	//db.QueueRun()

	// init commands
	RegisterHandlers()

	// log end of init
	upn = models.QueryUPN()
	log.WithFields(log.Fields{
		"upn": upn.String(),
	}).Info("Meatpistol Init Successful")

	// start listening for clients
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Errorf("listen: %s", errors.ErrorStack(err))
		return
	}

	// create new grpc server
	creds := credentials.NewTLS(config.TLS)
	gs = grpc.NewServer(
		grpc.Creds(creds),
		grpc.RPCCompressor(grpc.NewGZIPCompressor()),
		grpc.RPCDecompressor(grpc.NewGZIPDecompressor()),
	)

	// register services
	mp.RegisterChannelServer(gs, &channel.Server{})
	mp.RegisterConsoleServer(gs, &conSvc{})
	mp.RegisterLinkServer(gs, &linkSvc{})

	// register SIGINT handler for CTRL-C
	interrupted := false
	signals := make(chan os.Signal, 1)
	signal.Notify(signals,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
	go func() {

		// wait for signal or channel close
		sig := <-signals

		// trigger server shutdown if required
		if sig != nil {
			interrupted = true
			m := map[os.Signal]string{
				syscall.SIGINT:  "SIGINT interrupt program",
				syscall.SIGTERM: "SIGTERM software termination signal",
				syscall.SIGQUIT: "SIGQUIT quit program",
			}
			stop(m[sig])
		}
	}()

	// ensure all sessions start as stopped
	if err := db.CloseSessions(db.DB, "startup"); err != nil {
		log.WithError(err).Info("db.CloseSessions()")
	}
	log.WithFields(log.Fields{
		"addr": addr,
	}).Info("Ready to serve...")

	// serve RPC clients (server loop)
	reflection.Register(gs)
	err = gs.Serve(ln)

	// filter out invalid errors (https://github.com/grpc/grpc-go/issues/1017)
	if strings.Contains(err.Error(), "use of closed network connection") {
		err = nil
	}

	// ensure stop is called in case it hasn't been yet
	stop("unexpected halt")

	// finish writing event queue to database
	// db.QueueWait() TODO: remove me after adding channel manager workers

	// ensure all active sessions are stopped
	if err := db.CloseSessions(db.DB, "shutdown"); err != nil {
		log.WithError(err).Info("db.CloseSessions()")
	}

	// close all open streams
	/* TODO: replace with channel manager
	if errs := streamdb.Close(); errs != nil {
		for _, e := range errs {
			log.Errorf("streamdb.Close(): %s", errors.ErrorStack(e))
		}
	}
	*/

	log.WithFields(log.Fields{
		"runtime": time.Since(startTime),
	}).Info("Server Shutdown")
}

// Stop meatpistol daemon.
func stop(reason string) {
	stopOnce.Do(func() {

		// log halting message
		log.WithFields(log.Fields{
			"reason": reason,
		}).Info("Halting...")

		// stop rpc server
		gs.Stop()
		// (ceyx) TODO: get gs.GracefulStop() working
	})
}
