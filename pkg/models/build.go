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

type Build struct {
	ID          uuid.UUID `json:"build_id"`
	Name        string    `json:"build_name"`
	Hash        string    `json:"build_hash"`
	Log         string    `json:"build_log"`
	Options     *Options  `json:"build_opt"`
	StartedAt   time.Time `json:"started_at"`
	StoppedAt   time.Time `json:"stopped_at"`
	SessionID   uuid.UUID `json:"session_id"`
	OperationID uuid.UUID `json:"operation_id"`
	BlueprintID uuid.UUID `json:"blueprint_id"`
}

func NewBuild(sessionID uuid.UUID, blueprintID uuid.UUID) *Build {
	return &Build{
		ID:          NewUUID(),
		SessionID:   sessionID,
		Options:     NewOptions(),
		BlueprintID: blueprintID,
		StartedAt:   time.Now().UTC(),
	}
}

// Presents build summary in human readable table.
func (b *Build) String() string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.AppendBulk([][]string{
		{showKey("id"), b.ID.String()},
		{showKey("hash"), b.Hash},
		{showKey("session_id"), b.SessionID.String()},
		{showKey("operation_id"), b.OperationID.String()},
		{showKey("blueprint_id"), b.BlueprintID.String()},
		{showKey("started_at"), showTime(b.StartedAt)},
		{showKey("stopped_at"), showTime(b.StoppedAt)},
	})
	table.Render()
	return strings.TrimSpace(w.String()) + "\n" + b.Options.String()
}

// Presents list of builds in a human readable table.
func TableBuilds(builds []*Build) string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetRowLine(true)
	table.SetHeader([]string{
		showHeader("name"),
		showHeader("hash"),
		showHeader("started_at"),
	})
	for _, b := range builds {
		table.Append([]string{
			b.Name,
			b.Hash,
			showTime(b.StartedAt),
		})
	}
	table.Render()
	return strings.TrimSpace(w.String())
}
