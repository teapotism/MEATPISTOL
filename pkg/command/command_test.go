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

package command_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/sfdcsec/meatpistol/pkg/command"
)

func TestCommand(t *testing.T) {
	T := command.T

	T.Dynamic("blueprints", func(string) []string {
		return []string{"a", "b"}
	})

	T.Handler("con.ping", func(i interface{}, args command.Args) error {
		t.Log(fmt.Sprintf("invoked - ping ts=%s", args["ts"]))
		return nil
	})
	T.Handler("con.help", func(i interface{}, args command.Args) error {
		t.Log(fmt.Sprintf("invoked - help"))
		return nil
	})
	T.Handler("con.echo", func(i interface{}, args command.Args) error {
		t.Log(fmt.Sprintf("invoked - echo s='%s'", args["s"]))
		return nil
	})
	T.Handler("blueprint.option_set", func(i interface{}, args command.Args) error {
		t.Log(fmt.Sprintf("invoked - set k='%s' v='%s'", args["key"], args["value"]))
		return nil
	})
	T.Handler("show.option", func(i interface{}, args command.Args) error {
		t.Log(fmt.Sprintf("invoked - show options"))
		return nil
	})
	T.Handler("show.blueprint", func(i interface{}, args command.Args) error {
		t.Log(fmt.Sprintf("invoked - show blueprints name='%s'", args["name"]))
		return nil
	})

	t.Log("\n" + T.String())
	t.Log(T.Usage())

	check := func(b bool, e error) {
		if e != nil {
			t.Log(fmt.Sprintf("error: %s", e))
		}
		if b == (e != nil) {
			t.Fail()
		}
	}

	check(true, T.Invoke(nil, "help"))
	check(true, T.Invoke(nil, "echo this is an echo"))
	check(true, T.Invoke(nil, "echo"))
	check(true, T.Invoke(nil, "set C2_HOST 127.0.0.1"))
	check(true, T.Invoke(nil, "options"))
	check(true, T.Invoke(nil, "blueprints"))
	check(true, T.Invoke(nil, "blueprints demo"))
	check(false, T.Invoke(nil, "set C2_HOST"))
	check(false, T.Invoke(nil, "options fail"))
	check(false, T.Invoke(nil, "blueprints demo fail"))
	check(true, T.Invoke(nil, "ping "+time.Now().Format(time.RFC3339Nano)))

	T.DynamicFallback(testFallback)
	t.Log(T.Query("blueprints"))
	t.Log(T.Query("rick"))
	t.Log(T.Query("morty"))
}

func testFallback(s string) func(string) []string {
	return func(string) []string {
		return []string{s, "foo", "bar"}
	}
}
