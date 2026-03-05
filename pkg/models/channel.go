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
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/olekukonko/tablewriter"
	"github.com/pkg/errors"
)

// -- go:generate stringer -type=Type

type ChannelType string
type ChannelAction int

const (
	ChannelTypeRaw     ChannelType = "raw"
	ChannelTypeFile    ChannelType = "file"
	ChannelTypeStdin   ChannelType = "stdin"
	ChannelTypeStdout  ChannelType = "stdout"
	ChannelTypeConsole ChannelType = "console"
	ChannelTypeHistory ChannelType = "history"
)

const (
	_ ChannelAction = iota
	ChannelActionOpen
	ChannelActionAttach
	ChannelActionDetach
	ChannelActionRead
	ChannelActionWrite
	ChannelActionSeek
	ChannelActionClose
	ChannelActionStat
)

// Collection is a group of logically associated Channels.
// Typically this is used to represent a single operator
// command or action. Channels involving communication
// related to that action are attached to the collection.
type Collection struct {
	ID          uuid.UUID    `json:"collection_id"`
	Name        string       `json:"collection_name"`
	StartedAt   time.Time    `json:"started_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	StoppedAt   time.Time    `json:"stopped_at"`
	Channels    *StringSlice `json:"channels,omitempty"`
	SessionID   uuid.UUID    `json:"session_id"`
	OperationID uuid.UUID    `json:"operation_id"`
}

// Channel supports persistent, asynchronous, distributed
// communication between a source and destination client.
// It is a many-reader/many-writer interface, similar to
// a shared file that is append-only. All channels belong
// to a Collection.
type Channel struct {
	ID           uuid.UUID `json:"channel_id"`
	Name         string    `json:"channel_name"`
	Type         string    `json:"channel_type"`
	Mode         int       `json:"channel_mode"`
	Size         int64     `json:"channel_size"`
	Cap          int64     `json:"channel_cap"`
	StartedAt    time.Time `json:"started_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	StoppedAt    time.Time `json:"stopped_at"`
	ClientSrcID  uuid.UUID `json:"client_src"`
	ClientDstID  uuid.UUID `json:"client_dst"`
	CollectionID uuid.UUID `json:"collection_id"`
}

// Channels maintain an audit log of following client actions:
// attach/detach/read/write/seek/stat/stop
// TODO(ceyx): change uuid primary key to bigserial.
type ChannelEvent struct {
	ID        uuid.UUID     `json:"channel_event_id"`
	Off       int64         `json:"channel_event_off,omitempty"`
	Len       int           `json:"channel_event_len,omitempty"`
	Action    ChannelAction `json:"channel_event_action"`
	Timestamp time.Time     `json:"channel_event_ts"`
	ChannelID uuid.UUID     `json:"channel_id"`
	SessionID uuid.UUID     `json:"session_id"`
}

// Create new collection with no channels.
func NewCollection(name string, sessionID uuid.UUID, operationID uuid.UUID) *Collection {
	now := time.Now().UTC()
	return &Collection{
		ID:          NewUUID(),
		Name:        name,
		StartedAt:   now,
		UpdatedAt:   now,
		SessionID:   sessionID,
		OperationID: operationID,
		Channels:    NewStringSlice(),
	}
}

// Creates new Channel between src and dst clients.
// After creation it can be configured as required.
func NewChannel(collectionID uuid.UUID, name string, src uuid.UUID, dst uuid.UUID) *Channel {
	now := time.Now().UTC()
	return &Channel{
		ID:           NewUUID(),
		Name:         name,
		StartedAt:    now,
		UpdatedAt:    now,
		ClientSrcID:  src,
		ClientDstID:  dst,
		CollectionID: collectionID,
	}
}

// Helper function to create basic event.
func NewChannelEvent(channelID uuid.UUID, sessionID uuid.UUID, action ChannelAction,
	off int64, n int) *ChannelEvent {
	return &ChannelEvent{
		ID:        NewUUID(),
		Off:       off,
		Len:       n,
		Action:    action,
		Timestamp: time.Now().UTC(),
		ChannelID: channelID,
		SessionID: sessionID,
	}
}

// Stop prevents any future writes to the channel.
func (c *Channel) Stop() bool {
	if !c.IsClosed() {
		c.StoppedAt = time.Now().UTC()
		return true
	}
	return false
}

// Returns if the stream has been closed.
func (c *Channel) IsClosed() bool {
	return !IsNullTime(c.StoppedAt)
}

// Returns channel from collectionName:channelName format.
func LookupChannel(name string, db *sqlx.DB) (*Channel, error) {

	// convert name to channelID
	tok := strings.Split(name, ":")
	if len(tok) != 2 {
		return nil, errors.New("invalid name")
	}

	// fetch channel
	ch := &Channel{}
	if err := SQL("channel_by_scoped_name").Get(ch, tok[0], tok[1]); err != nil {
		return nil, errors.WithStack(err)
	}

	return ch, nil
}

// Presents Collection information in a human readable table.
func TableCollection(c *Collection) string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.AppendBulk([][]string{
		{showKey("id"), c.ID.String()},
		{showKey("name"), c.Name},
		{showKey("started_at"), showTime(c.StartedAt)},
		{showKey("updated_at"), showTime(c.UpdatedAt)},
		{showKey("stopped_at"), showTime(c.StoppedAt)},
		{showKey("session"), SessionResolve(c.SessionID)},
		{showKey("operation"), OperationResolve(c.OperationID)},
	})
	table.Render()
	return strings.TrimSpace(w.String())
}

// Presents list of Collections in human readable table.
func TableCollections(collections []*Collection) string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetRowLine(true)
	table.SetHeader([]string{
		//showHeader("id"),
		showHeader("name"),
		showHeader("started_at"),
		showHeader("updated_at"),
		//showHeader("stopped_at"),
		showHeader("session"),
		//showHeader("operation"),
	})
	for _, c := range collections {
		table.Append([]string{
			// c.ID.String(),
			c.Name,
			showTime(c.StartedAt),
			showRelativeTime(c.UpdatedAt),
			//showTime(c.StoppedAt),
			SessionResolve(c.SessionID),
			//OperationResolve(c.OperationID),
		})
	}
	table.Render()
	return strings.TrimSpace(w.String())
}

// Presents Channel information in a human readable table.
func TableChannel(c *Channel) string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.AppendBulk([][]string{
		//{showKey("id"), c.ID.String()},
		{showKey("name"), c.Name},
		{showKey("type"), c.Type},
		{showKey("mode"), strconv.FormatInt(int64(c.Mode), 10)},
		{showKey("size"), strconv.FormatUint(uint64(c.Size), 10)},
		{showKey("cap"), strconv.FormatUint(uint64(c.Cap), 10)},
		{showKey("started_at"), showTime(c.StartedAt)},
		{showKey("updated_at"), showRelativeTime(c.UpdatedAt)},
		{showKey("stopped_at"), showTime(c.StoppedAt)},
		{showKey("client_src"), ClientResolve(c.ClientSrcID)},
		{showKey("client_dst"), ClientResolve(c.ClientDstID)},
		{showKey("collection"), CollectionResolve(c.CollectionID)},
	})
	table.Render()
	return strings.TrimSpace(w.String())
}

// Presents list of streams in a human readable table.
func TableChannels(channels []*Channel) string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetRowLine(true)
	table.SetHeader([]string{
		showHeader("x"),
		showHeader("name"),
		//showHeader("mode"),
		//showHeader("src"),
		//showHeader("dst"),
		showHeader("size"),
		//showHeader("%"),
		showHeader("updated_at"),
	})
	for _, c := range channels {
		table.Append([]string{
			showCond(c.IsClosed(), "Y", ""),
			fmt.Sprintf("%s:%s", CollectionResolve(c.CollectionID), c.Name),
			//strconv.FormatInt(int64(c.Mode), 10),
			//ClientResolve(c.ClientSrcID),
			//ClientResolve(c.ClientDstID),
			showByteSize(uint64(c.Size)),
			//showPercent(uint64(c.Size), uint64(c.Cap)),
			showRelativeTime(c.UpdatedAt),
		})
	}
	table.Render()
	return strings.TrimSpace(w.String())
}
