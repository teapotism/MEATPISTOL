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
	"math/rand"
	"os"
	"time"

	"github.com/juju/errors"
	"github.com/sfdcsec/meatpistol/pkg/config"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/pkg/log"
)

// path keys
const (
	BinPath    = "bin"
	LogPath    = "log"
	CredPath   = "cred"
	StreamPath = "stream"
)

// client globals
var (
	client      *Client
	flagPort    int
	flagHost    string
	flagVerbose bool
)

// Meatpistol Console (mpfconsole)
func main() {
	start := time.Now()
	rand.Seed(time.Now().UnixNano())

	flag.IntVar(&flagPort, "p", 8443, "server port")
	flag.StringVar(&flagHost, "a", "localhost", "server host")
	flag.BoolVar(&flagVerbose, "v", false, "verbose logging")
	flag.Parse()

	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Fprintf(os.Stderr, mp.Version())
		return
	}

	// override host with env var
	envHost := os.Getenv("MEATPISTOL_HOST")
	if flagHost == "localhost" && envHost != "" {
		flagHost = envHost
	}

	// initialise meatpistol sub-systems
	if err := config.Init(config.Options{
		Verbose:      flagVerbose,
		IdentityFile: "mpfconsole.pem",
		LoadCommands: true,
		LoadNetwork:  true,
		LoadLog:      true,
	}); err != nil {
		log.Errorf("init: %s", errors.ErrorStack(err))
		return
	}

	// create client
	client = NewClient()

	// init commands
	if err := RegisterCommands(); err != nil {
		log.Error(errors.ErrorStack(err))
	}

	// connect to meatpistol network
	if err := client.Connect(flagHost, flagPort); err != nil {
		log.Error(errors.ErrorStack(err))
		return
	}
	log.Info("Connected to Meatpistol Daemon")

	// run client
	if err := client.Run(); err != nil {
		log.Error(errors.ErrorStack(err))
	}

	// display exit info
	runtime := time.Since(start)
	log.WithFields(log.Fields{
		"reason":  client.StopReason(),
		"runtime": runtime.String(),
	}).Debug("Client halting")
}
