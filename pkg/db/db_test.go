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

package db_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/sfdcsec/meatpistol/pkg/cache"
	"github.com/sfdcsec/meatpistol/pkg/config"
	"github.com/sfdcsec/meatpistol/pkg/db"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/meatpistol/pkg/models"
	"github.com/sfdcsec/pkg/log"
)

func TestDB(t *testing.T) {

	// initialise meatpistol sub-systems
	if err := config.Init(config.Options{
		Verbose:      true,
		LoadLog:      true,
		LoadConfig:   true,
		LoadDatabase: true,
		DatabaseWipe: true,
	}); err != nil {
		log.Errorf("error: %s", err)
	}

	// fetch and present operation
	op, err := models.OperationByName(db.DB, mp.DefaultOperation)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("\n" + op.String())

	// fetch and present operator
	o, err := models.ClientByName(db.DB, mp.DefaultOperator)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("\n" + o.String())

	// prepare some info
	upn := models.QueryUPN()
	sa := models.SockAddr{
		IP:   "127.0.0.1",
		Port: 443,
	}

	// create new session
	s := models.NewSession(o.ID, upn, sa, "v1")
	if err := s.Insert(db.DB); err != nil {
		t.Fatal(err)
	}
	sessionStr := s.String()
	t.Log("\n" + sessionStr)

	// fetch session using cache
	start := time.Now()
	session := cache.GetSession(s.ID)
	if session == nil {
		t.Fatal(errors.New("session not found"))
	}
	t.Log(fmt.Sprintf("Fresh:  %v", time.Since(start)))

	// fetch session again checking improved time
	start = time.Now()
	session = cache.GetSession(s.ID)
	if session == nil {
		t.Fatal(errors.New("session not found"))
	}
	t.Log(fmt.Sprintf("Cached: %v", time.Since(start)))

	// verify session details are correct
	if sessionStr != session.String() {
		t.Log("session mismatch")
		t.Log(sessionStr)
		t.Log(session.String())
		t.Fail()
	}

	// create new blueprint
	b := models.NewBlueprint("test", o.ID, "description")
	if err := b.Insert(db.DB); err != nil {
		t.Fatal(err)
	}

	// fetch
	b2, err := models.BlueprintByName(db.DB, b.Name)
	if err != nil {
		t.Fatal(err)
	}

	// update blueprint
	if err := b2.Update(db.DB); err != nil {
		t.Fatal(err)
	}

	// close all sessions
	if err := db.CloseSessions(db.DB, "testing"); err != nil {
		t.Fatal(err)
	}
}
