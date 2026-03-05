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
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/jmoiron/sqlx/reflectx"
	"github.com/juju/errors"
	_ "github.com/lib/pq"
	"github.com/sfdcsec/pkg/log"
)

// global database
var DB *sqlx.DB
var tables = []string{
	"operations",
	"clients",
	"sessions",
	"collections",
	"channels",
	"channel_events",
	"blueprints",
	"builds",
	"operators",
	"implants",
	"events",
}
var functions = []string{
	"now_utc()",
	"null_time()",
	"null_uuid()",
}

func Wipe() error {
	for _, t := range tables {
		q := fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE;", t)
		if _, err := DB.Exec(q); err != nil {
			return errors.Annotate(err, q)
		}
	}
	for _, f := range functions {
		q := fmt.Sprintf("DROP FUNCTION IF EXISTS %s CASCADE;", f)
		if _, err := DB.Exec(q); err != nil {
			return errors.Annotate(err, q)
		}
	}
	return nil
}

func SchemaValid() bool {
	q := `
		SELECT COUNT(*) 
		FROM information_schema.tables
		WHERE table_schema = 'public';
	`
	var count int
	if err := DB.Get(&count, q); err != nil {
		log.Error(err)
		return false
	}
	return count == len(tables)
}

func ConnectString(p *Profile) string {
	s := fmt.Sprintf("host=%s port=%d dbname=%s", p.Host, p.Port, p.Database)
	if len(p.User) > 0 {
		s += fmt.Sprintf(" user=%s", p.User)
	}
	if len(p.Pass) > 0 {
		s += fmt.Sprintf(" password=%s", p.Pass)
	}
	if p.SSL {
		s += fmt.Sprintf(" sslmode=require")
	} else {
		s += fmt.Sprintf(" sslmode=disable")
	}
	return s
}

// Connect to the backend database.
func Connect(s string) error {

	// connect to db (this will also ping to confirm connection is valid)
	//s := ConnectString(p)
	db, err := sqlx.Connect("postgres", s)
	if err != nil {
		log.Debug(s)
		return err
	}

	// setup custom name mapping
	db.Mapper = reflectx.NewMapperFunc("json", strings.ToLower)
	DB = db

	return nil
}

// Disconnect from backend database.
func Disconnect() error {
	return DB.Close()
}

func ExecuteSchema(schema string) error {
	for _, q := range strings.Split(schema, ";") {
		qs := string(q) + ";"
		if _, err := DB.Exec(qs); err != nil {
			return errors.Trace(err)
		}
	}
	return nil
}
