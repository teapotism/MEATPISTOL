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
	"github.com/jmoiron/sqlx"
)

type Operator struct {
	*Client
	OperatorID  uuid.UUID `json:"operator_id"`
	BlueprintID uuid.UUID `json:"blueprint_id"`
	ImplantID   uuid.UUID `json:"implant_id"`
}

type Active struct {
	OperationID uuid.UUID `json:"operation_id"`
	BlueprintID uuid.UUID `json:"blueprint_id"`
	ImplantID   uuid.UUID `json:"implant_id"`
}

func NewOperator(name string) *Operator {
	o := &Operator{
		Client: NewClient(name, CLIENT_OPERATOR),
	}
	o.OperatorID = o.Client.ID
	return o
}

// Present implant info in human readable table.
func (i *Operator) String() string {
	return i.Client.String()
}

// Present a list of client Operators in human readable table.
func TableOperators(operators []*Operator) string {
	c := make([]*Client, 0)
	for _, i := range operators {
		c = append(c, i.Client)
	}
	return TableClients(c)
}

// Returns operator's active id's.
func ActiveIDs(db *sqlx.DB, operatorID uuid.UUID) (a Active, err error) {
	err = SQL("operator_active_ids").Get(&a, operatorID)
	return
}

// Returns active blueprint, if any.
func ActiveBlueprint(db *sqlx.DB, operatorID uuid.UUID) (*Blueprint, error) {
	b := &Blueprint{}
	if err := SQL("operator_active_blueprint").Get(b, operatorID); err != nil {
		return nil, err
	}
	return b, nil
}

// Returns active implant, if any.
func ActiveImplant(db *sqlx.DB, operatorID uuid.UUID) (*Implant, error) {
	i := &Implant{}
	if err := SQL("operator_active_implant").Get(i, operatorID); err != nil {
		return nil, err
	}
	return i, nil
}

// Set active operation.
func SelectOperation(db *sqlx.DB, clientID uuid.UUID, name string) error {
	_, err := SQL("select_operation_by_name").Exec(name, clientID)
	return err
}

// Set active blueprint.
func SelectBlueprint(db *sqlx.DB, operatorID uuid.UUID, name string) error {
	_, err := SQL("select_blueprint_by_name").Exec(name, operatorID)
	return err
}

// Set active implant.
// TODO(ceyx): would be nice to tie prompt change into this to centralise it.
func SelectImplant(db *sqlx.DB, operatorID uuid.UUID, name string) error {
	_, err := SQL("select_client_by_name_and_type").Exec(
		name, CLIENT_IMPLANT, operatorID,
	)
	return err
}

// Clears active blueprint.
func ClearBlueprint(db *sqlx.DB, operatorID uuid.UUID) error {
	_, err := SQL("operator_blueprint_clear").Exec(operatorID)
	return err
}

// TODO(ceyx): standardise naming convention for these.
// Clears active implant.
func ClearImplant(db *sqlx.DB, operatorID uuid.UUID) error {
	_, err := SQL("operator_implant_clear").Exec(operatorID)
	return err
}
