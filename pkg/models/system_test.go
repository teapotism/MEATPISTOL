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
	"strings"
	"testing"

	"github.com/sfdcsec/meatpistol/pkg/models"
)

func TestUPN(t *testing.T) {

	// create upn, convert to string
	upn := models.QueryUPN()
	s := upn.String()
	t.Log(s)

	// convert back from string
	o := models.StringToUPN(s)
	t.Log(o.String())

	// test for equality
	if !upn.Equals(o) {
		t.Fail()
	}
}

func TestSockAddr(t *testing.T) {

	// create and convert to string
	sa := models.SockAddr{
		IP:   "127.0.0.1",
		Port: 1337,
	}
	s := sa.String()
	t.Log(s)

	// convert back from string, test for equality
	o := models.StringToSockAddr(s)
	if !sa.Equals(o) {
		t.Log(o.String())
		t.Fail()
	}

	// check nil port
	sa.Port = 0
	s = sa.String()
	t.Log(s)
	if strings.Contains(s, ":") {
		t.Fail()
	}

	// check nil addr
	sa.IP = ""
	sa.Port = 8080
	s = sa.String()
	t.Log(s)
	if !strings.HasPrefix(s, ":") {
		t.Fail()
	}

	// check ipv6 addr
	str := "[::1]:1337"
	sa = models.StringToSockAddr(str)
	s = sa.String()
	t.Log(s)
	if sa.IP != "[::1]" {
		t.Fail()
	} else if sa.Port != 1337 {
		t.Fail()
	}

	// check only ip
	str = "192.168.0.1"
	sa = models.StringToSockAddr(str)
	s = sa.String()
	t.Log(s)
	if sa.IP != str {
		t.Fail()
	} else if sa.Port != 0 {
		t.Fail()
	}
}
