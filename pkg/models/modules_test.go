// Copyright 2017, The Meatpistol Open Source Project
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
	"fmt"
	"path/filepath"
	"testing"

	"github.com/sfdcsec/meatpistol/pkg/models"
)

var (
	dir       = "testdata"
	moduleDir = filepath.Join(dir, "modules")
)

func TestModule_Scan(t *testing.T) {
	mm := models.Modules

	// scan module dir
	stats := mm.Scan(moduleDir)
	if len(stats.Errors) > 0 {
		for _, err := range stats.Errors {
			t.Log(fmt.Sprintf("%s: %s", err.Dir, err.Error))
		}
		t.Fail()
	}

	// log stats
	t.Log(fmt.Sprintf("Loaded: %d, Errors: %d (%v)",
		len(stats.Loaded), len(stats.Errors), stats.LoadTime))

	// display module details
	names := mm.Keys()
	for _, m := range names {
		t.Log("\n" + mm.Get(m).String())
	}
	t.Log("\n" + models.TableModules([]*models.Module{mm.Get(names[0])}))
}
