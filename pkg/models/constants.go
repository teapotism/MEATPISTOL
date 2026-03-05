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
	"fmt"
	"strings"
	"time"

	humanize "github.com/dustin/go-humanize"
	"github.com/google/uuid"
	"github.com/sfdcsec/pkg/crypto"
)

//go:generate stringer -type=Status
//go:generate stringer -type=ClientType

type Status int
type ClientType int

// link commands
const (
	LinkExit = "link_exit"
	LinkPong = "link_pong"
)

// General status labels for meatpistol objects.
// e.g. Clients, Streams etc.
const (
	STATUS_NEW Status = iota
	STATUS_IDLE
	STATUS_ACTIVE
	STATUS_CLOSED
	STATUS_UNAVAIL
)

// Meatpistol network client types.
const (
	CLIENT_OPERATOR ClientType = iota
	CLIENT_IMPLANT
)

// Create new time-based UUID as meatpistol primary key.
func NewUUID() uuid.UUID {
	return uuid.Must(uuid.NewUUID())
}

// UUIDToName resolver
type UUIDResolver func(id uuid.UUID) string

var (
	ClientResolve     UUIDResolver = NoResolve
	ChannelResolve    UUIDResolver = NoResolve
	CollectionResolve UUIDResolver = NoResolve
	SessionResolve    UUIDResolver = NoResolve
	BlueprintResolve  UUIDResolver = NoResolve
	OperationResolve  UUIDResolver = NoResolve
)

func TestResolve(id uuid.UUID) string {
	return "TestResolved"
}

func NoResolve(id uuid.UUID) string {
	return "id:" + id.String()[:8]
}

// Formats common timestamps.
func showTime(t time.Time) string {
	if IsNullTime(t) {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// Formats time as standard date only.
func showDate(t time.Time) string {
	if IsNullTime(t) {
		return ""
	}
	return t.UTC().Format("02-Jan-2006")
}

// Formats human readable relative timestamps.
func showRelativeTime(t time.Time) string {
	if IsNullTime(t) {
		return ""
	}
	return humanize.Time(t)
}

// Formats certificate.
func showCert(c *crypto.Identity) string {
	if c == nil {
		return ""
	}
	cert := c.Certificate
	return fmt.Sprintf("%s (expires %s)", c.Name(), showTime(cert.NotAfter))
}

// Formats size, in bytes.
func showByteSize(u uint64) string {
	return humanize.Bytes(u)
}

// Formats percentage progress.
func showPercent(cur uint64, max uint64) string {
	if max == 0 {
		return ""
	}
	return fmt.Sprintf("%.2f", float64(cur)/float64(max))
}

// Formats key strings.
func showKey(s string) string {
	return strings.ToLower(s)
}

// Formats header strings.
func showHeader(s string) string {
	return strings.Split(s, "_")[0]
}

// Formats conditional values/expressions into custom strings.
func showCond(b bool, t string, f string) string {
	if b {
		return t
	}
	return f
}

func IsNullTime(t time.Time) bool {
	return t.IsZero() || t.Year() < 2000
}
