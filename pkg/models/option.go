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
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/olekukonko/tablewriter"
	"github.com/ttacon/chalk"
)

// TODO(ceyx): add support for data validation for ranges/lists.

var (
	all     = make(map[string]bool)
	allLock sync.Mutex
)

// Generic key/value option with default value and required flag.
type Option struct {
	Value    string `json:"value,omitempty"`
	Default  string `json:"default,omitempty"`
	Required bool   `json:"required,omitempty"`
}

// Container of options.
type Options struct {
	m map[string]*Option
	sync.Mutex
}

// Deep copy of options object.
func (o *Options) Copy(from *Options) {
	o.Clear()
	for k, v := range from.m {
		o.Add(k, *v)
	}
}

func (o *Options) Clear() {
	o.m = make(map[string]*Option)
}

// Create new options container.
func NewOptions() *Options {
	return &Options{
		m: make(map[string]*Option, 0),
	}
}

// Returns list of option names used by modules.
func AllOptions() (s []string) {
	allLock.Lock()
	defer allLock.Unlock()
	for k, _ := range all {
		s = append(s, k)
	}
	return
}

// Json marshalling should redirect to internal map.
func (o *Options) MarshalJSON() ([]byte, error) {
	return json.Marshal(o.m)
}

// Json unmarshalling should redirect to internal map.
func (o *Options) UnmarshalJSON(b []byte) error {
	err := json.Unmarshal(b, &o.m)
	allLock.Lock()
	for k, _ := range o.m {
		all[k] = true
	}
	allLock.Unlock()
	return err
}

// SQL driver interface
func (o *Options) Value() (driver.Value, error) {
	data, err := o.MarshalJSON()
	if err != nil {
		return nil, err
	}
	return string(data), nil
}

// SQL driver interface
func (o *Options) Scan(src interface{}) error {

	switch src := src.(type) {
	case nil:
		*o = *NewOptions()
		return nil

	case string:
		if src == "" {
			*o = *NewOptions()
			return nil
		}
		if err := o.UnmarshalJSON([]byte(src)); err != nil {
			return fmt.Errorf("Scan: %v", err)
		}

	case []byte:
		if len(src) == 0 {
			*o = *NewOptions()
			return nil
		}
		if err := o.UnmarshalJSON(src); err != nil {
			return fmt.Errorf("Scan: %v", err)
		}

	default:
		return fmt.Errorf("Scan: unable to scan type %T into Options", src)
	}

	return nil
}

// Returns the number of options in the container.
func (o *Options) Count() int {
	o.Lock()
	defer o.Unlock()
	return len(o.m)
}

// Checks all required options are set with values or defaults.
func (o *Options) Valid() bool {
	o.Lock()
	defer o.Unlock()
	for _, opt := range o.m {
		if opt.Required && len(opt.Value) == 0 && len(opt.Default) == 0 {
			return false
		}
	}
	return true
}

// Returns if a provided option key exists in the container.
func (o *Options) Exists(k string) bool {
	o.Lock()
	defer o.Unlock()
	_, ok := o.m[k]
	return ok
}

// Returns list of option key names found in the container.
func (o *Options) Keys() (s []string) {
	for k, _ := range o.m {
		s = append(s, k)
	}
	sort.Strings(s)
	return
}

// Add new option to container.
// Ignored if option already exists.
func (o *Options) Add(k string, opt Option) {
	o.Lock()
	defer o.Unlock()
	if _, ok := o.m[k]; !ok {
		o.m[k] = &opt
	}

	// record in global option list (tab completion)
	allLock.Lock()
	all[k] = true
	allLock.Unlock()
}

// Return option's value. If no value is set then default is returned.
// Empty string indicates either option isn't in the container or that
// there was no valid value or default value set.
func (o *Options) Get(k string) string {
	o.Lock()
	defer o.Unlock()

	if opt, ok := o.m[k]; ok {
		if len(opt.Value) > 0 {
			return opt.Value
		} else if len(opt.Value) == 0 && len(opt.Default) > 0 {
			return opt.Default
		}
	}

	return ""
}

// Getter to retrieve the internal option.
func (o *Options) get(k string) *Option {
	o.Lock()
	defer o.Unlock()
	return o.m[k]
}

// Update the value of an option in the container.
// Ignored if the option doesn't exist.
func (o *Options) Set(k string, v string) {
	o.Lock()
	defer o.Unlock()

	opt, ok := o.m[k]
	if !ok {
		opt = &Option{}
		o.m[k] = opt
	}
	opt.Value = strings.TrimSpace(v)

	// record in global option list (tab completion)
	allLock.Lock()
	all[k] = true
	allLock.Unlock()
}

// Removes an option from the container.
func (o *Options) Unset(k string) {
	o.Lock()
	defer o.Unlock()
	if _, ok := o.m[k]; ok {
		delete(o.m, k)
	}
}

func (o *Options) Union(other *Options) *Options {
	opt := NewOptions()
	opt.Copy(o)
	for k, v := range other.m {
		opt.Add(k, *v)
	}
	return opt
}

func (o *Options) Intersect(other *Options) *Options {
	opt := NewOptions()
	for k, v := range o.m {
		if other.Exists(k) {
			opt.Add(k, *v)
		}
	}
	return opt
}

func (o *Options) Map() map[string]string {
	m := make(map[string]string)
	for k, _ := range o.m {
		m[k] = o.Get(k)
	}
	return m
}

// Returns string representation of options.
func (o *Options) String() string {
	o.Lock()
	defer o.Unlock()

	// handle empty case
	if len(o.m) == 0 {
		return ""
	}

	// sort key values
	keys := make([]string, 0)
	for k := range o.m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// create table
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetHeader([]string{
		showHeader("key"),
		showHeader("required"),
		showHeader("default"),
		showHeader("value"),
	})

	// add table row for each option
	s := chalk.White.NewStyle().WithTextStyle(chalk.Dim)
	for _, k := range keys {
		opt := o.m[k]
		table.Append([]string{
			k,
			showCond(opt.Required, "Y", ""),
			s.Style(opt.Default),
			opt.Value,
		})
	}

	// build table and return
	table.Render()
	return strings.TrimSpace(w.String())
}
