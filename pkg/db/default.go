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

package db

import (
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/meatpistol/pkg/models"
)

// Helper function to populate database defaults.
func PopulateDefaults(db *sqlx.DB) error {

	// default operation
	op := models.NewOperation(mp.DefaultOperation, "Default operation.")
	if err := op.Insert(db); err != nil {
		return err
	}

	// default operator
	o := models.NewOperator(mp.DefaultOperator)
	o.OperationID = op.ID
	if err := o.Client.Insert(db); err != nil {
		return err
	}
	if err := o.Insert(db); err != nil {
		return err
	}

	// default blueprint
	b := models.NewBlueprint(mp.DefaultBlueprint, o.ID, "Default malware blueprint.")
	for _, m := range strings.Split(mp.DefaultModules, "\n") {
		b.Add(strings.TrimSpace(m))
	}
	if err := b.Insert(db); err != nil {
		return err
	}

	// add modules TODO(ceyx):

	// default implant
	i := models.NewImplant(mp.DefaultImplant)
	i.OperationID = op.ID
	if err := i.Client.Insert(db); err != nil {
		return err
	}
	if err := i.Insert(db); err != nil {
		return err
	}

	return nil
}
