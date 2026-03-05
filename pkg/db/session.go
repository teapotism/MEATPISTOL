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

package db

import (
	"context"
	"errors"

	"google.golang.org/grpc/metadata"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/sfdcsec/meatpistol/pkg/cache"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/meatpistol/pkg/models"
)

// error types
var (
	errInvalid = errors.New("session invalid")
	errExpired = errors.New("session expired")
	errDenied  = errors.New("access denied")
)

// Retrieve session key from context.
func SessionFromContext(ctx context.Context) (*models.Session, error) {

	// extract metadata
	md, ok := metadata.FromContext(ctx)
	if !ok {
		return nil, errInvalid
	}

	// extract session key
	m, ok := md[mp.SessionKey]
	if !ok || len(m) == 0 {
		return nil, errInvalid
	}

	// parse session key
	sessionID, err := uuid.Parse(m[0])
	if err != nil {
		return nil, errInvalid
	}

	// request session info from cache
	s := cache.GetSession(sessionID)
	if s == nil {
		return nil, errDenied
	}

	// validate session
	if !s.Valid() {
		return nil, errExpired
	}

	return s, nil
}

// Stops all active sessions.
func CloseSessions(db *sqlx.DB, reason string) error {
	_, err := models.SQL("close_sessions").Exec(reason)
	return err
}
