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
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/olekukonko/tablewriter"
	"github.com/sfdcsec/pkg/crypto"
)

// Meatpistol general network client.
type Client struct {
	ID          uuid.UUID        `json:"client_id"`
	Name        string           `json:"client_name"`
	Type        ClientType       `json:"client_type"`
	Cert        *crypto.Identity `json:"client_cert"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
	RevokedAt   time.Time        `json:"revoked_at"`
	OperationID uuid.UUID        `json:"operation_id"`
	LastUPN     string           `json:"last_upn"`
	LastReason  string           `json:"last_reason"`
}

// Create new empty client for parsing into.
func NewEmptyClient() *Client {
	return &Client{}
}

// Create new meatpistol network client.
func NewClient(name string, t ClientType) *Client {
	now := time.Now().UTC()
	return &Client{
		ID:        NewUUID(),
		Name:      name,
		Type:      t,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Helper function to determine if this is a valid client.
func (c *Client) Valid() bool {
	return IsNullTime(c.RevokedAt)
}

// Helper function to determine if the client is currently connected.
func (c *Client) IsConnected() bool {
	return c.LastReason == ""
}

// Present client info in human readable table.
func (c *Client) String() string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.AppendBulk([][]string{
		//{showKey("id"), c.ID.String()},
		{showKey("name"), c.Name},
		{showKey("type"), c.Type.String()},
		{showKey("cert"), showCert(c.Cert)},
		{showKey("operation"), OperationResolve(c.OperationID)},
		{showKey("created_at"), showTime(c.CreatedAt)},
		{showKey("updated_at"), showTime(c.UpdatedAt)},
		{showKey("revoked_at"), showTime(c.RevokedAt)},
		{showKey("last_upn"), c.LastUPN},
		{showKey("last_reason"), c.LastReason},
	})
	table.Render()
	return strings.TrimSpace(w.String())
}

// Returns client row header labels.
func rowHeader() []string {
	return []string{
		showHeader("X"),
		showHeader("name"),
		//showHeader("operation"),
		showHeader("created_at"),
		showHeader("active"),
		showHeader("upn"),
		showHeader("reason"),
	}
}

// Returns row column strings for client.
func (c *Client) rowSlice() []string {
	return []string{
		showCond(c.Valid(), "", "Y"),
		c.Name,
		//OperationResolve(c.OperationID),
		showTime(c.CreatedAt),
		showRelativeTime(c.UpdatedAt),
		c.LastUPN,
		c.LastReason,
	}
}

// Creates sorted slice of client names with map for indexing.
func sortedRows(clients []*Client) ([]string, map[string]*Client) {
	m := make(map[string]*Client, 0)
	keys := make([]string, 0)
	for _, c := range clients {
		keys = append(keys, c.Name)
		m[c.Name] = c
	}
	sort.Strings(keys)
	return keys, m
}

// Presents client info in human readable table.
func TableClients(clients []*Client) string {
	keys, m := sortedRows(clients)
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetHeader(rowHeader())
	for _, k := range keys {
		table.Append(m[k].rowSlice())
	}
	table.Render()
	return strings.TrimSpace(w.String())
}
