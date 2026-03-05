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
	"strings"
	"time"

	"github.com/juju/errors"
	"github.com/sfdcsec/meatpistol/pkg/db"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/pkg/log"
)

// TODO(ceyx) use contexts here to greater advantage to terminate
//            links when required.

// Global gRPC link service.
type linkSvc struct{}

// Link heartbeat constants.
const (
	keepAliveInterval = 3 * time.Second
	keepAliveTimeout  = 3 * keepAliveInterval
	ctxCancel         = "context canceled"
)

// maintain constant link with implant
func (s *linkSvc) KeepAlive(stream mp.Link_KeepAliveServer) error {

	// initial session request
	m, err := stream.Recv()
	if err != nil {
		return errors.Trace(err)
	}

	// authenticate and create new session
	die := make(chan error, 1)
	session, err := db.OpenSession(m, stream, die)
	if err != nil {
		return errors.Trace(err)
	}

	// close session upon link failure
	reason := "link closed"
	defer func() {
		if err := db.StopSession(session.ID, reason); err != nil {
			log.WithFields(log.Fields{
				"session_id": session.ID.String(),
				"error":      err,
			}).Info("Session.Stop")
		}
	}()

	// heartbeat loop to monitor for client disconnection
	heartbeat := make(chan *mp.LinkMsg, 3)

	// heartbeat listen loop
	// receives client link messages and detects network failure
	go func() {
		var err error
		for {
			m, err := stream.Recv()
			if err != nil {
				if err == io.EOF || strings.Contains(err.Error(), ctxCancel) {
					err = nil
				} else {
					log.WithError(err).Debug("Link.Recv")
				}
				break
			}
			if s, ok := m.M[mp.ErrorTag]; ok {
				log.WithError(errors.New(s)).Info("Link.RemoteError")
			}
			heartbeat <- m
		}
		die <- err
	}()

	// watchdog loop
	// kills client session on error or heartbeat timeout
	for {
		select {
		case <-heartbeat:
		case <-time.After(keepAliveTimeout):
			reason = "link timeout"
			log.Info("link timeout")
			return nil
		case e := <-die:
			if e != nil {
				reason = e.Error()
			}
			return nil
		}
	}
}
