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
	"bytes"
	"fmt"
	"html/template"
	"io/ioutil"
	"log"
	"reflect"
	"regexp"
	"strings"

	wordwrap "github.com/mitchellh/go-wordwrap"
	"github.com/sfdcsec/meatpistol/pkg/models"
)

var schemaPrefix = "" // "meatpistol."

// TODO(ceyx) clean this up now that it works... it's a mess!
// also add unit test generation for models.

func sql_gen(i interface{}) string {
	s := generateInsert(i) + "\n" + generateUpdate(i)
	s += generateSqlStubs(i) + "\n"
	return s
}

func model_gen(i interface{}) string {
	return generateModelStubs(i) + "\n"
}

var header = `// Copyright 2017, The Meatpistol Authors. All rights reserved.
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

// AUTOMATICALLY GENERATED FILE. DO NOT EDIT.

`

var model_header = header + `import (
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/juju/errors"
)
`

var camel = regexp.MustCompile("(^[^A-Z]*|[A-Z]*)([A-Z][^A-Z]+|$)")

func underscore(s string) string {
	var a []string
	for _, sub := range camel.FindAllStringSubmatch(s, -1) {
		if sub[1] != "" {
			a = append(a, sub[1])
		}
		if sub[2] != "" {
			a = append(a, sub[2])
		}
	}
	return strings.ToLower(strings.Join(a, "_"))
}

func main() {

	s := ""
	s += sql_gen(models.Blueprint{})
	s += sql_gen(models.Build{})
	s += sql_gen(models.Collection{})
	s += sql_gen(models.Channel{})
	s += sql_gen(models.ChannelEvent{})
	s += sql_gen(models.Client{})
	s += sql_gen(models.Implant{})
	s += sql_gen(models.Operation{})
	s += sql_gen(models.Operator{})
	s += sql_gen(models.Session{})
	s = "    " + strings.Replace(s, "\n", "\n    ", -1)
	s = header + "var sql_generated = map[string]string{\n" + s + "}"
	if err := ioutil.WriteFile("stub_sql.gen.go", []byte(s), 0644); err != nil {
		log.Fatal(err)
	}

	s = model_header + "\n"
	s += model_gen(models.Blueprint{})
	s += model_gen(models.Build{})
	s += model_gen(models.Collection{})
	s += model_gen(models.Channel{})
	s += model_gen(models.ChannelEvent{})
	s += model_gen(models.Client{})
	s += model_gen(models.Implant{})
	s += model_gen(models.Operation{})
	s += model_gen(models.Operator{})
	s += model_gen(models.Session{})
	if err := ioutil.WriteFile("stub_model.gen.go", []byte(s), 0644); err != nil {
		log.Fatal(err)
	}

}

func generateInsert(iface interface{}) (s string) {
	t := reflect.TypeOf(iface)
	v := reflect.ValueOf(iface)
	table := underscore(t.Name())

	var src, dst string
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := strings.Split(field.Tag.Get("json"), ",")[0]

		if tag == "" {
			if v.Field(i).Kind() != reflect.Struct {
				continue
			}
			tt := v.Field(i).Type()
			for j := 0; j < tt.NumField(); j++ {
				field := tt.Field(j)
				tag := strings.Split(field.Tag.Get("json"), ",")[0]
				if tag == "" {
					continue
				}
				src += tag + ", "
				dst += ":" + tag + ", "
			}
			continue
		}
		src += tag + ", "
		dst += ":" + tag + ", "
	}

	src = strings.TrimRight(src, ", :")
	dst = strings.TrimRight(dst, ", :")
	src = wordwrap.WrapString(src, 72)
	dst = wordwrap.WrapString(dst, 72)
	src = strings.Replace("        "+src, "\n", "\n        ", -1)
	dst = strings.Replace("        "+dst, "\n", "\n        ", -1)

	s = fmt.Sprintf("\"%s_insert\": `\n", table)
	s += "    INSERT INTO " + schemaPrefix + table + "s (\n"
	s += src + "\n    ) VALUES (\n" + dst + "\n    )\n"
	s += "`,"

	return s
}

func generateUpdate(iface interface{}) (s string) {
	t := reflect.TypeOf(iface)
	v := reflect.ValueOf(iface)
	table := underscore(t.Name())

	first := true
	s = fmt.Sprintf("\"%s_update\": `\n", table)
	s += "    UPDATE " + schemaPrefix + table + "s\n    SET "
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := strings.Split(field.Tag.Get("json"), ",")[0]
		if tag == "" {
			if v.Field(i).Kind() != reflect.Struct {
				continue
			}
			tt := v.Field(i).Type()
			for j := 0; j < tt.NumField(); j++ {
				field := tt.Field(j)
				tag := strings.Split(field.Tag.Get("json"), ",")[0]
				if tag == "" {
					continue
				}
				s += "        " + tag + " = :" + tag + ",\n"
			}
			continue
		}
		if first {
			first = false
		} else {
			s += "        "
		}
		s += tag + " = :" + tag + ",\n"
	}

	id := underscore(t.Name()) + "_id"
	s = strings.TrimRight(s, ", \n")
	s += "\n    WHERE " + id + " = :" + id
	s += "\n`,"

	return s
}

type Stub struct {
	Type   string
	Var    string
	Key    string
	Update string
}

func NewStub(iface interface{}) Stub {
	t := reflect.TypeOf(iface)
	name := t.Name()
	return Stub{
		Type: name,
		Key:  underscore(name),
		Var:  strings.ToLower(name[:1]),
	}
}

var stub_sql_base = `
"{{.Key}}_by_id": ~
	SELECT * FROM ` + schemaPrefix + `{{.Key}}s WHERE {{.Key}}_id = ?
~,`
var stub_sql_name = `
"{{.Key}}_by_name": ~
	SELECT * FROM ` + schemaPrefix + `{{.Key}}s WHERE {{.Key}}_name = ?
~,`
var stub_sql_filter = `
"{{.Key}}s_by_filter": ~
	SELECT * FROM ` + schemaPrefix + `{{.Key}}s
	WHERE {{.Key}}_name LIKE ? LIMIT ?
~,`
var stub_sql_filter_ordered = `
"{{.Key}}s_by_filter": ~
	SELECT * FROM ` + schemaPrefix + `{{.Key}}s
	WHERE {{.Key}}_name LIKE ? 
	ORDER BY {{.Update}} DESC LIMIT ?
~,`
var stub_sql_limit = `
"{{.Key}}s_by_limit": ~
	SELECT * FROM ` + schemaPrefix + `{{.Key}}s
	ORDER BY {{.Update}} DESC LIMIT ?
~,`
var stub_sql_name_limit = `
"{{.Key}}_names_by_limit": ~
	SELECT {{.Key}}_name FROM ` + schemaPrefix + `{{.Key}}s
	ORDER BY {{.Update}} DESC LIMIT ?
~,`

func generateSqlStubs(iface interface{}) string {
	t := reflect.TypeOf(iface)
	stub := NewStub(iface)

	hasName := false
	stub_template := stub_sql_base
	if _, ok := t.FieldByName("Name"); ok {
		hasName = true
		stub_template += stub_sql_name
	}

	hasLimit := false
	if _, ok := t.FieldByName("UpdatedAt"); ok &&
		stub.Type != "Implant" && stub.Type != "Operator" {
		stub.Update = "updated_at"
		stub_template += stub_sql_limit
		hasLimit = true
	} else if _, ok := t.FieldByName("StartedAt"); ok {
		stub.Update = "started_at"
		stub_template += stub_sql_limit
		hasLimit = true
	} else if _, ok := t.FieldByName("OpenedAt"); ok {
		stub.Update = "opened_at"
		stub_template += stub_sql_limit
		hasLimit = true
	}

	if hasName && hasLimit {
		stub_template += stub_sql_name_limit + stub_sql_filter_ordered
	} else if hasName {
		stub_template += stub_sql_filter
	}

	stub_template = strings.Replace(stub_template, "~", "`", -1)
	tmpl, err := template.New("stub").Parse(stub_template)
	if err != nil {
		panic(err)
	}

	b := new(bytes.Buffer)
	err = tmpl.Execute(b, stub)
	if err != nil {
		panic(err)
	}

	return b.String()
}

func generateModelStubs(iface interface{}) string {
	t := reflect.TypeOf(iface)
	stub := NewStub(iface)

	stub_template := stub_base
	if _, ok := t.FieldByName("Name"); ok {
		stub_template += stub_with_name
	}

	if _, ok := t.FieldByName("UpdatedAt"); ok {
		stub.Update = stub.Var + ".UpdatedAt = time.Now().UTC()\n    "
	}

	tmpl, err := template.New("stub").Parse(stub_template)
	if err != nil {
		panic(err)
	}

	b := new(bytes.Buffer)
	err = tmpl.Execute(b, stub)
	if err != nil {
		panic(err)
	}

	return b.String()
}

var stub_base = `// --- {{.Key}} ---

// Inserts current {{.Key}} to database.
func ({{.Var}} *{{.Type}}) Insert(db *sqlx.DB) error {
    _, err := SQLNamed("{{.Key}}_insert").Exec({{.Var}})
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Updates database with current {{.Key}} data.
func ({{.Var}} *{{.Type}}) Update(db *sqlx.DB) error {
    {{.Update}}_, err := SQLNamed("{{.Key}}_update").Exec({{.Var}})
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Retrieve {{.Key}} from database by ID.
func {{.Type}}ByID(db *sqlx.DB, id uuid.UUID) (*{{.Type}}, error) {
    {{.Var}} := &{{.Type}}{}
    if err := SQL("{{.Key}}_by_id").Get({{.Var}}, id); err != nil {
        return nil, errors.Trace(err)
    }
    return {{.Var}}, nil
}

// Returns most recent 'n' {{.Key}}s.
func {{.Type}}sByLimit(db *sqlx.DB, n int) ([]*{{.Type}}, error) {
    var {{.Var}} []*{{.Type}}
    if err := SQL("{{.Key}}s_by_limit").Select(&{{.Var}}, n); err != nil {
        return nil, errors.Trace(err)
    }
    return {{.Var}}, nil
}
`

var stub_with_name = `
// Retrieve {{.Key}} from database by Name.
func {{.Type}}ByName(db *sqlx.DB, name string) (*{{.Type}}, error) {
    {{.Var}} := &{{.Type}}{}
    if err := SQL("{{.Key}}_by_name").Get({{.Var}}, name); err != nil {
        return nil, errors.Trace(err)
    }
    return {{.Var}}, nil
}

// Retrieve string slice of names for {{.Key}}s matching LIKE filter.
func {{.Type}}sByFilter(db *sqlx.DB, q string, n int) ([]*{{.Type}}, error) {
    var {{.Var}} []*{{.Type}}
	if err := SQL("{{.Key}}s_by_filter").Select(&{{.Var}}, "%"+q+"%", n); err != nil {
		return nil, errors.Trace(err)
	}
    return {{.Var}}, nil
}

// Retrieve string slice of names for 'n' most recent {{.Key}}s.
func {{.Type}}NamesByLimit(db *sqlx.DB, n int) ([]string, error) {
	var s []string
	if err := SQL("{{.Key}}_names_by_limit").Select(&s, n); err != nil {
		return nil, errors.Trace(err)
	}
    return s, nil
}
`
