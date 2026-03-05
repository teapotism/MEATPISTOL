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
	"time"

	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/meatpistol/pkg/models"
	"github.com/sfdcsec/pkg/log"
	"github.com/sfdcsec/pkg/std"
)

// Helper function to process incoming link messages.
func (c *Client) handleLink(m *mp.LinkMsg) error {

	// check for new prompt
	if s, ok := m.M[mp.PromptTag]; ok {
		log.Debugf("prompt: %s", s)
		p := formatPrompt(s, -1)
		c.console.SetPrompt(p)
	}

	// check for messages to print out
	if s, ok := m.M[mp.EchoTag]; ok {
		c.console.Printf("%s", s)
	}

	// check for commands
	switch m.M[mp.CommandTag] {
	case models.LinkExit:
		c.Stop("link exit")
	case models.LinkPong:
		now := time.Now().UTC()
		a, _ := time.Parse(time.RFC3339Nano, m.M[mp.StartedTag])
		b, _ := time.Parse(time.RFC3339Nano, m.M[mp.StoppedTag])
		c.console.Printf("pong rtt=%s [%s+%s]\n",
			std.RoundDuration(now.Sub(a), time.Millisecond),
			std.RoundDuration(b.Sub(a), time.Millisecond),
			std.RoundDuration(now.Sub(b), time.Millisecond),
		)
	}

	return nil
}
