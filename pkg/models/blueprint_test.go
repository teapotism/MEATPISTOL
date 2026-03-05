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

package models_test

import (
	"testing"

	"github.com/sfdcsec/meatpistol/pkg/models"
)

func TestBlueprint(t *testing.T) {

	models.Modules.Add(&models.Module{
		Name:   "testmod",
		Author: "this_person",
	})

	// create blueprint
	bp := models.NewBlueprint("TestBp", models.NewUUID(), "Test blueprint.")

	// add a module
	bp.Add("testmod")
	bp.Options.Set("TEST_KEY", "test value")

	// display single
	t.Log("\n" + bp.String())

	// display slice
	t.Log("\n" + models.TableBlueprints([]*models.Blueprint{bp}))
}
