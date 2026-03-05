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

package models_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/sfdcsec/meatpistol/pkg/models"
)

// Test config object.
type Config struct {
	Options *models.Options `json:"options"`
}

// Test data.
var s = []byte(`{
    "options": {
        "testdefault": {
            "default": "bar"
        },
        "testrequired": {
            "required": true
        },
        "testvalue": {
            "value": "foo"
        }
    }
}`)

// Test creation and basic use of options.
func TestOption_New(t *testing.T) {
	o := models.NewOptions()
	if o.Count() != 0 {
		t.Fail()
	}
}

// Test marshalling and unmarshalling.
func TestOption_Marshalling(t *testing.T) {

	// unmarshal from json
	var cfg Config
	if err := json.Unmarshal(s, &cfg); err != nil {
		t.Fatal(err)
	}
	t.Log("\n" + cfg.Options.String())

	// marshal to json
	b, err := json.MarshalIndent(&cfg, "", "    ")
	if err != nil {
		t.Fatal(err)
	}

	// verify that result is the same
	if !bytes.Equal(b, s) {
		t.Log(string(b))
		t.Log(len(b), "!=", len(s))
		t.Fail()
	}
}

// Test value extraction from an option.
func TestOption_Value(t *testing.T) {

	// unmarshal from json
	var cfg Config
	if err := json.Unmarshal(s, &cfg); err != nil {
		t.Fatal(err)
	}
	o := cfg.Options

	// check values returned by Get
	if v := o.Get("testdefault"); v != "bar" {
		t.Log("testdefault = ", v)
		t.Fail()
	}
	if v := o.Get("testrequired"); v != "" {
		t.Log("testrequired = ", v)
		t.Fail()
	}
	if v := o.Get("testvalue"); v != "foo" {
		t.Log("testvalue = ", v)
		t.Fail()
	}

	// set values to override default
	o.Set("testdefault", "lorem")
	o.Set("testvalue", "ipsum")

	// check override - (value)
	if v := o.Get("testvalue"); v != "ipsum" {
		t.Log("testvalue =", v)
		t.Fail()
	}

	// check override - (default)
	if v := o.Get("testdefault"); v != "lorem" {
		t.Log("testdefault =", v)
		t.Fail()
	}

	// test that Add doesn't overwrite existing options
	o.Add("testvalue", models.Option{
		Value: "yolo",
	})

	// check value
	if v := o.Get("testvalue"); v != "ipsum" {
		t.Log("testvalue = ", v)
		t.Fail()
	}

	// test that Add correctly adds new option if not existing
	o.Add("testadd", models.Option{
		Value:   "yolo",
		Default: "swaggins",
	})

	// check value
	if v := o.Get("testadd"); v != "yolo" {
		t.Log("testadd = ", v)
		t.Fail()
	}
}

// Test options validation.
func TestOption_Valid(t *testing.T) {

	// unmarshal from json
	var cfg Config
	if err := json.Unmarshal(s, &cfg); err != nil {
		t.Fatal(err)
	}
	o := cfg.Options

	// check options are invalid (required option missing value)
	if o.Valid() {
		t.Fail()
	}

	// unset an option - testing Exists()
	if !o.Exists("testrequired") {
		t.Fail()
	}
	o.Unset("testrequired")
	if o.Exists("testrequired") {
		t.Fail()
	}

	// check it's now valid
	if !o.Valid() {
		t.Fail()
	}

	// now add required option with a value
	o.Add("testvalid", models.Option{
		Default:  "nomnomnom",
		Required: true,
	})

	// check it's still valid
	if !o.Valid() {
		t.Fail()
	}
}
