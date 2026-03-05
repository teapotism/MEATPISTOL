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
	"strings"

	"github.com/juju/errors"
	"github.com/sfdcsec/meatpistol/pkg/command"
	"github.com/sfdcsec/meatpistol/pkg/db"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/pkg/log"
	"golang.org/x/net/context"
)

var (
	errNoActive    = errors.New("no active selection")
	errFault       = errors.New("unexpected fault")
	errNotFound    = errors.New("resource not found")
	errInvalid     = errors.New("invalid argument")
	errDownstream  = errors.New("downstream error")
	errUnavailable = errors.New("resource unavailable")
)

type conSvc struct{}

// Process raw input commands from mpfconsole.
func (s *conSvc) Handle(ctx context.Context, r *mp.ConsoleMsg) (*mp.ConsoleMsg, error) {

	// retrieve session
	session, err := db.SessionFromContext(ctx)
	if err != nil {
		return &mp.ConsoleMsg{}, errors.Trace(err)
	}

	// retrieve link
	link, ok := db.Links.Get(session.ID)
	if !ok {
		return &mp.ConsoleMsg{}, errNotFound
	}

	// clear link msg
	// TODO(ceyx): is this an async issue?
	link.Msg = &mp.ConsoleMsg{}

	// invoke command handler
	cmd := strings.TrimSpace(r.S)
	log.WithFields(log.Fields{
		"cmd": cmd,
	}).Debug("Console.Handle")
	if err := command.T.Invoke(link, cmd); err != nil {
		return &mp.ConsoleMsg{}, errors.Trace(err)
	}

	return link.Msg, nil
}

// Process command tree dynamic tab completion requests.
func (s *conSvc) Query(ctx context.Context, r *mp.ConsoleMsg) (*mp.ConsoleMsg, error) {
	return &mp.ConsoleMsg{
		Lines: command.T.Query(r.S),
	}, nil
}
