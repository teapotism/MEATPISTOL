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

func TestSession(t *testing.T) {

	// create fake client
	u := models.QueryUPN()
	addr := models.SockAddr{
		IP:   "127.0.0.1",
		Port: 443,
	}
	v := "v1.0"

	// create session
	s := models.NewSession(models.NewUUID(), u, addr, v)

	// display single
	t.Log("\n" + s.String())

	// display slice
	t.Log("\n" + models.TableSessions([]*models.Session{s}))
}
