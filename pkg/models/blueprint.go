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
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/olekukonko/tablewriter"
	"github.com/sfdcsec/pkg/log"
)

// TODO(ceyx): add filter function that given a list of modules
//             removes the ones that are not valid to add to the bp

// Malware blueprint with modules list + build options.
// Don't use in multiple go-routines as no sync is provided.
type Blueprint struct {
	ID          uuid.UUID    `json:"blueprint_id"`
	Name        string       `json:"blueprint_name"`
	Description string       `json:"blueprint_desc,omitempty"`
	Options     *Options     `json:"blueprint_opt,omitempty"`
	Core        string       `json:"core,omitempty"`
	Modules     *StringSlice `json:"modules,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	ClientID    uuid.UUID    `json:"client_id"`
}

// Create new empty malware blueprint.
func NewBlueprint(name string, clientID uuid.UUID, desc string) *Blueprint {
	now := time.Now().UTC()
	return &Blueprint{
		ID:          NewUUID(),
		Name:        name,
		ClientID:    clientID,
		Description: desc,
		Modules:     NewStringSlice(),
		Options:     NewOptions(),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// Adds a module name to the blueprint.
// Any configurable options associated with the module are
// added to the blueprint. Existing values are not overwritten.
// (ceyx) TODO: extend module validation here
func (b *Blueprint) Add(name string) error {

	// check module exists
	m := Modules.Get(name)
	if m == nil {
		return errors.New("module not found")
	}

	// there can only be one core
	if m.Core {
		if b.Core != "" {
			return errors.New("core already present")
		}
		b.Core = m.Name
	} else {
		b.Modules.Add(m.Name)
	}

	// add options from module to blueprint
	keys := m.Options.Keys()
	for _, k := range keys {
		o := m.Options.get(k)
		b.Options.Add(k, *o)
	}

	return nil
}

// Removes a module name from the blueprint.
// If any configurable options were added, they are not removed.
func (b *Blueprint) Del(name string) error {

	// is it the current core?
	if b.Core == name {
		b.Core = ""
		return nil
	}

	// otherwise find and remove it in module slice
	if !b.Modules.Del(name) {
		return errors.New("module not in blueprint")
	}

	return nil
}

// Helper function to retrieve all blueprint modules as slice.
func (b *Blueprint) GetModules() (mods []*Module) {

	core := Modules.Get(b.Core)
	if core != nil {
		mods = append(mods, core)
	}

	for _, name := range b.Modules.Slice() {
		m := Modules.Get(name)
		if m == nil {
			log.Infof("invalid module: %s", name)
			b.Modules.Del(name)
			continue
		}
		mods = append(mods, m)
	}
	return mods
}

// Presents blueprint summary in human readable table.
func (b *Blueprint) String() string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.AppendBulk([][]string{
		//{showKey("id"), b.ID.String()},
		{showKey("owner"), ClientResolve(b.ClientID)},
		{showKey("description"), b.Description},
		{showKey("core"), b.Core},
		{showKey("modules"), b.Modules.String()},
		{showKey("created_at"), showTime(b.CreatedAt)},
		{showKey("updated_at"), showTime(b.UpdatedAt)},
	})
	table.Render()
	return strings.TrimSpace(w.String()) + "\n" + b.Options.String()
}

// Presents list of blueprints in a human readable table.
func TableBlueprints(bps []*Blueprint) string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetRowLine(true)
	table.SetHeader([]string{
		showHeader("name"),
		showHeader("core"),
		showHeader("description"),
		showHeader("created"),
	})
	for _, b := range bps {
		table.Append([]string{
			b.Name,
			b.Core,
			b.Description,
			showTime(b.CreatedAt),
		})
	}
	table.Render()
	return strings.TrimSpace(w.String())
}
