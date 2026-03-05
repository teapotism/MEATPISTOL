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

package command

type Args map[string]string
type DynamicFunc func(string) []string
type HandlerFunc func(interface{}, Args) error
type DynamicFuncBuilder func(string) func(string) []string

const (
	Default  = "*"
	RawInput = "_"
)

func init() {
	for cmd, s := range list {
		if err := T.Register(cmd, s); err != nil {
			panic(err)
		}
	}
}

var list = map[string]string{
	Default: "",

	// console
	"con.ping":  "ping {ts}...",
	"con.exit":  "exit|quit",
	"con.clear": "clear",
	"con.help":  "help",
	"con.echo":  "echo [s]...",
	"con.flush": "flush",

	// show
	"show.active":     "active",
	"show.option":     "options",
	"show.collection": "collections [name]:collections [n]",
	"show.channel":    "channels [name]:channels [n]",
	"show.module":     "modules [name]:modules",
	"show.implant":    "implants [name]:implants",
	"show.blueprint":  "blueprints [name]:blueprints",
	"show.operation":  "operations [name]:operations",
	"show.build":      "show builds [name]:builds",
	"show.operator":   "show operators [name]:operators",

	// new
	"new.blueprint": "new blueprint <name> [desc]...",
	"new.operation": "new operation <name> [desc]...",
	"new.operator":  "new operator <name> [desc]...",

	// select
	"select.operation": "use operation [name]:operations",
	"select.blueprint": "use blueprint [name]:blueprints",
	"select.implant":   "use implant [name]:implants",

	// access
	"admin.revoke": "admin revoke <name>:clients",
	"admin.wipe":   "admin wipe",

	// generators
	"gen.name": "generate name [n] [words]",

	// blueprints
	"blueprint.build":        "build [n]",
	"blueprint.status":       "status",
	"blueprint.module_add":   "add <name>:modules",
	"blueprint.module_del":   "del <name>:bp_modules",
	"blueprint.option_set":   "set <key>:options <value>",
	"blueprint.option_unset": "unset <key>:options",

	// implants
	"implant.sleep":    "sleep [secs]",
	"implant.process":  "shell|run [proc]...",
	"implant.execute":  "execute <cmd>...",
	"implant.get_file": "get_file <file>...",

	// channel
	"channel.view":     "cat <name>:channels",
	"channel.close":    "close <name>:channels",
	"channel.download": "download <name>:channels",

	// cloud
	"cloud.spinup":    "spinup <image>:images <name> [src_port] [proxy] [dst_port]",
	"cloud.instances": "instances",
	"cloud.terminate": "terminate <id>:instance_ids",
}
