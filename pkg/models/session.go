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

// Meatpistol network client session.
// All audit logs are linked to a specific client session (not just client ID).
// It's acceptable for a client to have multiple concurrent sessions.
type Session struct {
	ID         uuid.UUID `json:"session_id"`
	ClientID   uuid.UUID `json:"client_id"`
	Version    string    `json:"version"`
	StopReason string    `json:"stop_reason"`
	StartedAt  time.Time `json:"started_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	StoppedAt  time.Time `json:"stopped_at"`
	UPN
	SockAddr
}

// Create new empty client session for parsing into.
func NewEmptySession() *Session {
	return &Session{}
}

// Create new client session.
func NewSession(clientID uuid.UUID, u UPN, s SockAddr, v string) *Session {
	now := time.Now().UTC()
	return &Session{
		ID:        NewUUID(),
		ClientID:  clientID,
		UPN:       u,
		SockAddr:  s,
		Version:   v,
		StartedAt: now,
		UpdatedAt: now,
	}
}

// Helper function to determine if the session is still valid.
func (s *Session) Valid() bool {
	return IsNullTime(s.StoppedAt)
}

// Helper function to stop session.
func (s *Session) Stop(reason string) {
	s.StoppedAt = time.Now().UTC()
	s.StopReason = reason
}

// Presents session information in a human readable table.
func (s *Session) String() string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.AppendBulk([][]string{
		{showKey("id"), s.ID.String()},
		{showKey("client"), ClientResolve(s.ClientID)},
		{showKey("sock_addr"), s.SockAddr.String()},
		{showKey("upn"), s.UPN.String()},
		{showKey("version"), s.Version},
		{showKey("started_at"), showTime(s.StartedAt)},
		{showKey("updated_at"), showTime(s.UpdatedAt)},
		{showKey("stopped_at"), showTime(s.StoppedAt)},
		{showKey("stop_reason"), s.StopReason},
	})
	table.Render()
	return strings.TrimSpace(w.String())
}

// Presents list of streams in a human readable table.
func TableSessions(sessions []*Session) string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetRowLine(true)
	table.SetHeader([]string{
		showHeader("client"),
		showHeader("upn"),
		showHeader("addr"),
		showHeader("started_at"),
	})
	for _, s := range sessions {
		table.Append([]string{
			ClientResolve(s.ClientID),
			s.UPN.String(),
			s.SockAddr.String(),
			showRelativeTime(s.StartedAt),
		})
	}
	table.Render()
	return strings.TrimSpace(w.String())
}
