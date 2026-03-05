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

package models

import (
	"sort"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/juju/errors"
)

// TODO(ceyx): add check for empty string names in generated sql insert/update

var schemaPrefix = ""
var basic_stmt = make(map[string]*sqlx.Stmt, 0)
var named_stmt = make(map[string]*sqlx.NamedStmt, 0)

//var sql_generated = make(map[string]string)

// manually written SQL queries
var Q = map[string]string{
	"close_sessions": ` 
		UPDATE ` + schemaPrefix + `sessions
		SET (stopped_at,stop_reason) = (` + schemaPrefix + `now_utc(), ?)
		WHERE stopped_at = ` + schemaPrefix + `null_time()
	`,
	"select_operation_by_name": `
		UPDATE ` + schemaPrefix + `clients
		SET operation_id = (
			SELECT operation_id 
			FROM ` + schemaPrefix + `operations 
			WHERE operation_name = ?
		)
		WHERE client_id = ?
	`,
	"select_blueprint_by_name": `
		UPDATE ` + schemaPrefix + `operators
		SET blueprint_id = (
			SELECT blueprint_id 
			FROM ` + schemaPrefix + `blueprints 
			WHERE blueprint_name = ?
		)
		WHERE operator_id = ?
	`,
	"select_client_by_name_and_type": `
		UPDATE ` + schemaPrefix + `operators
		SET implant_id = (
			SELECT client_id 
			FROM ` + schemaPrefix + `clients 
			WHERE client_name = ? AND client_type = ?
		)
		WHERE operator_id = ?
	`,
	"client_revoke_by_name": `
		UPDATE ` + schemaPrefix + `clients
		SET revoked_at = ` + schemaPrefix + `now_utc()
		WHERE client_name = ?
	`,
	"client_active_operation": `
		SELECT * FROM ` + schemaPrefix + `operations
		WHERE operation_id = (
			SELECT operation_id FROM ` + schemaPrefix + `clients
			WHERE client_id = ?
		)
	`,
	"operator_active_ids": `
		SELECT clients.operation_id,operators.blueprint_id,operators.implant_id
		FROM ` + schemaPrefix + `clients,` + schemaPrefix + `operators
		WHERE clients.client_id = ? AND clients.client_id = operators.operator_id
	`,
	"operator_active_blueprint": `
		SELECT * FROM ` + schemaPrefix + `blueprints
		WHERE blueprint_id = (
			SELECT blueprint_id FROM ` + schemaPrefix + `operators
			WHERE operator_id = ?
		)
	`,
	"operator_active_implant": `
		SELECT * FROM ` + schemaPrefix + `clients
		WHERE client_id = (
			SELECT implant_id FROM ` + schemaPrefix + `operators
			WHERE operator_id = ?
		)
	`,
	"operator_blueprint_clear": `
		UPDATE ` + schemaPrefix + `operators
		SET blueprint_id = ` + schemaPrefix + `null_uuid()
		WHERE operator_id = ?
	`,
	"operator_implant_clear": `
		UPDATE ` + schemaPrefix + `operators
		SET implant_id = ` + schemaPrefix + `null_uuid()
		WHERE operator_id = ?
	`,
	"clients_by_type": `
		SELECT * FROM ` + schemaPrefix + `clients
		WHERE client_type = ? LIMIT ?
	`,
	"client_names_by_type": `
		SELECT client_name FROM ` + schemaPrefix + `clients
		WHERE client_type = ? LIMIT ?
	`,
	"client_sessions": `
		SELECT clients.client_id,client_type,user_name,host_name,
		session_id,started_at,stopped_at,stop_reason
		FROM ` + schemaPrefix + `clients,` + schemaPrefix + `sessions
		WHERE clients.client_id = sessions.client_id
		AND clients.client_id = ?
	`,
	"channel_by_scoped_name": `
		SELECT channel_id FROM ` + schemaPrefix + `channels
		WHERE collection_id = (
			SELECT collection_id 
			FROM ` + schemaPrefix + `collections
			WHERE collection_name = ?
		)
		AND channel_name = ?
	`,
}

// Prepares all meatpistol database Q ahead of time.
// This is good for a number of reasons, including:
// 1. wire efficiency, only params are sent over wire each query
// 2. fail fast, invalid Q are caught at start up
// 3. pay once, rather then prepare Q every time
func Prepare(db *sqlx.DB) error {

	// merge generated map
	for k, q := range sql_generated {
		Q[k] = q
	}

	// sort map keys so they're prepared in deterministic order
	keys := make([]string, 0)
	for k, _ := range Q {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// iterate over all sql Q
	for _, k := range keys {
		q := db.Rebind(Q[k])
		if strings.Contains(q, ":") {

			// handle named Q
			stmt, err := db.PrepareNamed(q)
			if err != nil {
				return errors.Annotate(err, k)
			}
			named_stmt[k] = stmt

		} else {

			// handle normal Q
			stmt, err := db.Preparex(q)
			if err != nil {
				return errors.Annotate(err, k)
			}
			basic_stmt[k] = stmt
		}
	}

	return nil
}

// Retrieve SQL query.
func SQL(s string) *sqlx.Stmt {
	if stmt, ok := basic_stmt[s]; ok {
		return stmt
	}
	panic("SQL '" + s + "' not found")
}

// Retrieve Named SQL query.
func SQLNamed(s string) *sqlx.NamedStmt {
	if stmt, ok := named_stmt[s]; ok {
		return stmt
	}
	panic("SQL '" + s + "' not found")
}
