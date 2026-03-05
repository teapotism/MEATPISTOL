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

// AUTOMATICALLY GENERATED FILE. DO NOT EDIT.

import (
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/juju/errors"
)

// --- blueprint ---

// Inserts current blueprint to database.
func (b *Blueprint) Insert(db *sqlx.DB) error {
    _, err := SQLNamed("blueprint_insert").Exec(b)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Updates database with current blueprint data.
func (b *Blueprint) Update(db *sqlx.DB) error {
    b.UpdatedAt = time.Now().UTC()
    _, err := SQLNamed("blueprint_update").Exec(b)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Retrieve blueprint from database by ID.
func BlueprintByID(db *sqlx.DB, id uuid.UUID) (*Blueprint, error) {
    b := &Blueprint{}
    if err := SQL("blueprint_by_id").Get(b, id); err != nil {
        return nil, errors.Trace(err)
    }
    return b, nil
}

// Returns most recent 'n' blueprints.
func BlueprintsByLimit(db *sqlx.DB, n int) ([]*Blueprint, error) {
    var b []*Blueprint
    if err := SQL("blueprints_by_limit").Select(&b, n); err != nil {
        return nil, errors.Trace(err)
    }
    return b, nil
}

// Retrieve blueprint from database by Name.
func BlueprintByName(db *sqlx.DB, name string) (*Blueprint, error) {
    b := &Blueprint{}
    if err := SQL("blueprint_by_name").Get(b, name); err != nil {
        return nil, errors.Trace(err)
    }
    return b, nil
}

// Retrieve string slice of names for blueprints matching LIKE filter.
func BlueprintsByFilter(db *sqlx.DB, q string, n int) ([]*Blueprint, error) {
    var b []*Blueprint
	if err := SQL("blueprints_by_filter").Select(&b, "%"+q+"%", n); err != nil {
		return nil, errors.Trace(err)
	}
    return b, nil
}

// Retrieve string slice of names for 'n' most recent blueprints.
func BlueprintNamesByLimit(db *sqlx.DB, n int) ([]string, error) {
	var s []string
	if err := SQL("blueprint_names_by_limit").Select(&s, n); err != nil {
		return nil, errors.Trace(err)
	}
    return s, nil
}

// --- build ---

// Inserts current build to database.
func (b *Build) Insert(db *sqlx.DB) error {
    _, err := SQLNamed("build_insert").Exec(b)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Updates database with current build data.
func (b *Build) Update(db *sqlx.DB) error {
    _, err := SQLNamed("build_update").Exec(b)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Retrieve build from database by ID.
func BuildByID(db *sqlx.DB, id uuid.UUID) (*Build, error) {
    b := &Build{}
    if err := SQL("build_by_id").Get(b, id); err != nil {
        return nil, errors.Trace(err)
    }
    return b, nil
}

// Returns most recent 'n' builds.
func BuildsByLimit(db *sqlx.DB, n int) ([]*Build, error) {
    var b []*Build
    if err := SQL("builds_by_limit").Select(&b, n); err != nil {
        return nil, errors.Trace(err)
    }
    return b, nil
}

// Retrieve build from database by Name.
func BuildByName(db *sqlx.DB, name string) (*Build, error) {
    b := &Build{}
    if err := SQL("build_by_name").Get(b, name); err != nil {
        return nil, errors.Trace(err)
    }
    return b, nil
}

// Retrieve string slice of names for builds matching LIKE filter.
func BuildsByFilter(db *sqlx.DB, q string, n int) ([]*Build, error) {
    var b []*Build
	if err := SQL("builds_by_filter").Select(&b, "%"+q+"%", n); err != nil {
		return nil, errors.Trace(err)
	}
    return b, nil
}

// Retrieve string slice of names for 'n' most recent builds.
func BuildNamesByLimit(db *sqlx.DB, n int) ([]string, error) {
	var s []string
	if err := SQL("build_names_by_limit").Select(&s, n); err != nil {
		return nil, errors.Trace(err)
	}
    return s, nil
}

// --- collection ---

// Inserts current collection to database.
func (c *Collection) Insert(db *sqlx.DB) error {
    _, err := SQLNamed("collection_insert").Exec(c)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Updates database with current collection data.
func (c *Collection) Update(db *sqlx.DB) error {
    c.UpdatedAt = time.Now().UTC()
    _, err := SQLNamed("collection_update").Exec(c)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Retrieve collection from database by ID.
func CollectionByID(db *sqlx.DB, id uuid.UUID) (*Collection, error) {
    c := &Collection{}
    if err := SQL("collection_by_id").Get(c, id); err != nil {
        return nil, errors.Trace(err)
    }
    return c, nil
}

// Returns most recent 'n' collections.
func CollectionsByLimit(db *sqlx.DB, n int) ([]*Collection, error) {
    var c []*Collection
    if err := SQL("collections_by_limit").Select(&c, n); err != nil {
        return nil, errors.Trace(err)
    }
    return c, nil
}

// Retrieve collection from database by Name.
func CollectionByName(db *sqlx.DB, name string) (*Collection, error) {
    c := &Collection{}
    if err := SQL("collection_by_name").Get(c, name); err != nil {
        return nil, errors.Trace(err)
    }
    return c, nil
}

// Retrieve string slice of names for collections matching LIKE filter.
func CollectionsByFilter(db *sqlx.DB, q string, n int) ([]*Collection, error) {
    var c []*Collection
	if err := SQL("collections_by_filter").Select(&c, "%"+q+"%", n); err != nil {
		return nil, errors.Trace(err)
	}
    return c, nil
}

// Retrieve string slice of names for 'n' most recent collections.
func CollectionNamesByLimit(db *sqlx.DB, n int) ([]string, error) {
	var s []string
	if err := SQL("collection_names_by_limit").Select(&s, n); err != nil {
		return nil, errors.Trace(err)
	}
    return s, nil
}

// --- channel ---

// Inserts current channel to database.
func (c *Channel) Insert(db *sqlx.DB) error {
    _, err := SQLNamed("channel_insert").Exec(c)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Updates database with current channel data.
func (c *Channel) Update(db *sqlx.DB) error {
    c.UpdatedAt = time.Now().UTC()
    _, err := SQLNamed("channel_update").Exec(c)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Retrieve channel from database by ID.
func ChannelByID(db *sqlx.DB, id uuid.UUID) (*Channel, error) {
    c := &Channel{}
    if err := SQL("channel_by_id").Get(c, id); err != nil {
        return nil, errors.Trace(err)
    }
    return c, nil
}

// Returns most recent 'n' channels.
func ChannelsByLimit(db *sqlx.DB, n int) ([]*Channel, error) {
    var c []*Channel
    if err := SQL("channels_by_limit").Select(&c, n); err != nil {
        return nil, errors.Trace(err)
    }
    return c, nil
}

// Retrieve channel from database by Name.
func ChannelByName(db *sqlx.DB, name string) (*Channel, error) {
    c := &Channel{}
    if err := SQL("channel_by_name").Get(c, name); err != nil {
        return nil, errors.Trace(err)
    }
    return c, nil
}

// Retrieve string slice of names for channels matching LIKE filter.
func ChannelsByFilter(db *sqlx.DB, q string, n int) ([]*Channel, error) {
    var c []*Channel
	if err := SQL("channels_by_filter").Select(&c, "%"+q+"%", n); err != nil {
		return nil, errors.Trace(err)
	}
    return c, nil
}

// Retrieve string slice of names for 'n' most recent channels.
func ChannelNamesByLimit(db *sqlx.DB, n int) ([]string, error) {
	var s []string
	if err := SQL("channel_names_by_limit").Select(&s, n); err != nil {
		return nil, errors.Trace(err)
	}
    return s, nil
}

// --- channel_event ---

// Inserts current channel_event to database.
func (c *ChannelEvent) Insert(db *sqlx.DB) error {
    _, err := SQLNamed("channel_event_insert").Exec(c)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Updates database with current channel_event data.
func (c *ChannelEvent) Update(db *sqlx.DB) error {
    _, err := SQLNamed("channel_event_update").Exec(c)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Retrieve channel_event from database by ID.
func ChannelEventByID(db *sqlx.DB, id uuid.UUID) (*ChannelEvent, error) {
    c := &ChannelEvent{}
    if err := SQL("channel_event_by_id").Get(c, id); err != nil {
        return nil, errors.Trace(err)
    }
    return c, nil
}

// Returns most recent 'n' channel_events.
func ChannelEventsByLimit(db *sqlx.DB, n int) ([]*ChannelEvent, error) {
    var c []*ChannelEvent
    if err := SQL("channel_events_by_limit").Select(&c, n); err != nil {
        return nil, errors.Trace(err)
    }
    return c, nil
}

// --- client ---

// Inserts current client to database.
func (c *Client) Insert(db *sqlx.DB) error {
    _, err := SQLNamed("client_insert").Exec(c)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Updates database with current client data.
func (c *Client) Update(db *sqlx.DB) error {
    c.UpdatedAt = time.Now().UTC()
    _, err := SQLNamed("client_update").Exec(c)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Retrieve client from database by ID.
func ClientByID(db *sqlx.DB, id uuid.UUID) (*Client, error) {
    c := &Client{}
    if err := SQL("client_by_id").Get(c, id); err != nil {
        return nil, errors.Trace(err)
    }
    return c, nil
}

// Returns most recent 'n' clients.
func ClientsByLimit(db *sqlx.DB, n int) ([]*Client, error) {
    var c []*Client
    if err := SQL("clients_by_limit").Select(&c, n); err != nil {
        return nil, errors.Trace(err)
    }
    return c, nil
}

// Retrieve client from database by Name.
func ClientByName(db *sqlx.DB, name string) (*Client, error) {
    c := &Client{}
    if err := SQL("client_by_name").Get(c, name); err != nil {
        return nil, errors.Trace(err)
    }
    return c, nil
}

// Retrieve string slice of names for clients matching LIKE filter.
func ClientsByFilter(db *sqlx.DB, q string, n int) ([]*Client, error) {
    var c []*Client
	if err := SQL("clients_by_filter").Select(&c, "%"+q+"%", n); err != nil {
		return nil, errors.Trace(err)
	}
    return c, nil
}

// Retrieve string slice of names for 'n' most recent clients.
func ClientNamesByLimit(db *sqlx.DB, n int) ([]string, error) {
	var s []string
	if err := SQL("client_names_by_limit").Select(&s, n); err != nil {
		return nil, errors.Trace(err)
	}
    return s, nil
}

// --- implant ---

// Inserts current implant to database.
func (i *Implant) Insert(db *sqlx.DB) error {
    _, err := SQLNamed("implant_insert").Exec(i)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Updates database with current implant data.
func (i *Implant) Update(db *sqlx.DB) error {
    i.UpdatedAt = time.Now().UTC()
    _, err := SQLNamed("implant_update").Exec(i)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Retrieve implant from database by ID.
func ImplantByID(db *sqlx.DB, id uuid.UUID) (*Implant, error) {
    i := &Implant{}
    if err := SQL("implant_by_id").Get(i, id); err != nil {
        return nil, errors.Trace(err)
    }
    return i, nil
}

// Returns most recent 'n' implants.
func ImplantsByLimit(db *sqlx.DB, n int) ([]*Implant, error) {
    var i []*Implant
    if err := SQL("implants_by_limit").Select(&i, n); err != nil {
        return nil, errors.Trace(err)
    }
    return i, nil
}

// Retrieve implant from database by Name.
func ImplantByName(db *sqlx.DB, name string) (*Implant, error) {
    i := &Implant{}
    if err := SQL("implant_by_name").Get(i, name); err != nil {
        return nil, errors.Trace(err)
    }
    return i, nil
}

// Retrieve string slice of names for implants matching LIKE filter.
func ImplantsByFilter(db *sqlx.DB, q string, n int) ([]*Implant, error) {
    var i []*Implant
	if err := SQL("implants_by_filter").Select(&i, "%"+q+"%", n); err != nil {
		return nil, errors.Trace(err)
	}
    return i, nil
}

// Retrieve string slice of names for 'n' most recent implants.
func ImplantNamesByLimit(db *sqlx.DB, n int) ([]string, error) {
	var s []string
	if err := SQL("implant_names_by_limit").Select(&s, n); err != nil {
		return nil, errors.Trace(err)
	}
    return s, nil
}

// --- operation ---

// Inserts current operation to database.
func (o *Operation) Insert(db *sqlx.DB) error {
    _, err := SQLNamed("operation_insert").Exec(o)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Updates database with current operation data.
func (o *Operation) Update(db *sqlx.DB) error {
    _, err := SQLNamed("operation_update").Exec(o)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Retrieve operation from database by ID.
func OperationByID(db *sqlx.DB, id uuid.UUID) (*Operation, error) {
    o := &Operation{}
    if err := SQL("operation_by_id").Get(o, id); err != nil {
        return nil, errors.Trace(err)
    }
    return o, nil
}

// Returns most recent 'n' operations.
func OperationsByLimit(db *sqlx.DB, n int) ([]*Operation, error) {
    var o []*Operation
    if err := SQL("operations_by_limit").Select(&o, n); err != nil {
        return nil, errors.Trace(err)
    }
    return o, nil
}

// Retrieve operation from database by Name.
func OperationByName(db *sqlx.DB, name string) (*Operation, error) {
    o := &Operation{}
    if err := SQL("operation_by_name").Get(o, name); err != nil {
        return nil, errors.Trace(err)
    }
    return o, nil
}

// Retrieve string slice of names for operations matching LIKE filter.
func OperationsByFilter(db *sqlx.DB, q string, n int) ([]*Operation, error) {
    var o []*Operation
	if err := SQL("operations_by_filter").Select(&o, "%"+q+"%", n); err != nil {
		return nil, errors.Trace(err)
	}
    return o, nil
}

// Retrieve string slice of names for 'n' most recent operations.
func OperationNamesByLimit(db *sqlx.DB, n int) ([]string, error) {
	var s []string
	if err := SQL("operation_names_by_limit").Select(&s, n); err != nil {
		return nil, errors.Trace(err)
	}
    return s, nil
}

// --- operator ---

// Inserts current operator to database.
func (o *Operator) Insert(db *sqlx.DB) error {
    _, err := SQLNamed("operator_insert").Exec(o)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Updates database with current operator data.
func (o *Operator) Update(db *sqlx.DB) error {
    o.UpdatedAt = time.Now().UTC()
    _, err := SQLNamed("operator_update").Exec(o)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Retrieve operator from database by ID.
func OperatorByID(db *sqlx.DB, id uuid.UUID) (*Operator, error) {
    o := &Operator{}
    if err := SQL("operator_by_id").Get(o, id); err != nil {
        return nil, errors.Trace(err)
    }
    return o, nil
}

// Returns most recent 'n' operators.
func OperatorsByLimit(db *sqlx.DB, n int) ([]*Operator, error) {
    var o []*Operator
    if err := SQL("operators_by_limit").Select(&o, n); err != nil {
        return nil, errors.Trace(err)
    }
    return o, nil
}

// Retrieve operator from database by Name.
func OperatorByName(db *sqlx.DB, name string) (*Operator, error) {
    o := &Operator{}
    if err := SQL("operator_by_name").Get(o, name); err != nil {
        return nil, errors.Trace(err)
    }
    return o, nil
}

// Retrieve string slice of names for operators matching LIKE filter.
func OperatorsByFilter(db *sqlx.DB, q string, n int) ([]*Operator, error) {
    var o []*Operator
	if err := SQL("operators_by_filter").Select(&o, "%"+q+"%", n); err != nil {
		return nil, errors.Trace(err)
	}
    return o, nil
}

// Retrieve string slice of names for 'n' most recent operators.
func OperatorNamesByLimit(db *sqlx.DB, n int) ([]string, error) {
	var s []string
	if err := SQL("operator_names_by_limit").Select(&s, n); err != nil {
		return nil, errors.Trace(err)
	}
    return s, nil
}

// --- session ---

// Inserts current session to database.
func (s *Session) Insert(db *sqlx.DB) error {
    _, err := SQLNamed("session_insert").Exec(s)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Updates database with current session data.
func (s *Session) Update(db *sqlx.DB) error {
    s.UpdatedAt = time.Now().UTC()
    _, err := SQLNamed("session_update").Exec(s)
	if err != nil {
    	return errors.Trace(err)
	}
	return nil
}

// Retrieve session from database by ID.
func SessionByID(db *sqlx.DB, id uuid.UUID) (*Session, error) {
    s := &Session{}
    if err := SQL("session_by_id").Get(s, id); err != nil {
        return nil, errors.Trace(err)
    }
    return s, nil
}

// Returns most recent 'n' sessions.
func SessionsByLimit(db *sqlx.DB, n int) ([]*Session, error) {
    var s []*Session
    if err := SQL("sessions_by_limit").Select(&s, n); err != nil {
        return nil, errors.Trace(err)
    }
    return s, nil
}

