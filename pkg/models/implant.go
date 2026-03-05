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
	"github.com/google/uuid"
	"github.com/sfdcsec/pkg/log"
)

type Implant struct {
	*Client
	ImplantID uuid.UUID `json:"implant_id"`
	BuildID   uuid.UUID `json:"build_id"`
}

func NewImplant(name string) *Implant {
	i := &Implant{
		Client: NewClient(name, CLIENT_IMPLANT),
	}
	i.ImplantID = i.Client.ID
	log.Infof("New Implant (%s) (%s)", name, i.Client.ID.String())
	return i
}

// Present implant info in human readable table.
func (i *Implant) String() string {
	return i.Client.String()
}

// Present a list of client Implants in human readable table.
func TableImplants(implants []*Implant) string {
	c := make([]*Client, 0)
	for _, i := range implants {
		c = append(c, i.Client)
	}
	return TableClients(c)
}
