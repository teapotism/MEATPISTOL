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
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/olekukonko/tablewriter"
)

// Red Team Operation
type Operation struct {
	ID          uuid.UUID `json:"operation_id"`
	Name        string    `json:"operation_name"`
	Description string    `json:"operation_desc,omitempty"`
	StartedAt   time.Time `json:"started_at"`
	StoppedAt   time.Time `json:"stopped_at,omitempty"`
}

// Create's new op with specified name and description.
func NewOperation(name, desc string) *Operation {
	return &Operation{
		ID:          NewUUID(),
		Name:        name,
		Description: desc,
		StartedAt:   time.Now().UTC(),
	}
}

// Sets the stop timestamp for an operation.
func (o *Operation) Stop() {
	o.StoppedAt = time.Now().UTC()
}

// Returns string representation of operation info.
func (o *Operation) String() string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.AppendBulk([][]string{
		//{showKey("id"), o.ID.String()},
		{showKey("name"), o.Name},
		{showKey("description"), o.Description},
		{showKey("started_at"), showTime(o.StartedAt)},
		{showKey("stopped_at"), showTime(o.StoppedAt)},
	})
	table.Render()
	return strings.TrimSpace(w.String())
}

// Returns string representation of operation info.
func TableOperations(ops []*Operation) string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{
		showHeader("name"),
		showHeader("description"),
		showHeader("started_at"),
		showHeader("stopped_at"),
	})
	for _, o := range ops {
		table.Append([]string{
			o.Name,
			o.Description,
			showTime(o.StartedAt),
			showTime(o.StoppedAt),
		})
	}
	table.Render()
	return strings.TrimSpace(w.String())
}
