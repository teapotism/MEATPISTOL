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

package mp

const (
	_ = iota
	BinPath
	LogPath
	CertPath
	BuildPath
	ChannelPath
	StoragePath
	KeyPath
)

var ModulePath string

// net: localhost:8443 (local/remote?)
// certs: mpfd.crt mpfd.key ca.key ca.crt --> save these as pem?
//
// -a :8443 					server address
// -i ~/mpfd.pem				identity file
//
// MEATPISTOL_PATH=$GOPATH/src/github.com/sfdcsec/meatpistol
// MEATPISTOL_MODS=$MEATPISTOL_PATH/module
// DATABASE_URL=postgres://mpfd:runthemeat@localhost:5432/mp (ssl=false)
// schema?

const (
	DefaultBlueprint = "demo"
	DefaultOperation = "default"
	DefaultOperator  = "ricksanchez"
	DefaultImplant   = "EvilMorty"
	DefaultModules   = `
		go-core
		go-exec
		go-file
		go-grpc
	`
	DefaultPath   = "$GOPATH/src/github.com/sfdcsec/meatpistol"
	ENV_MEAT_PATH = "MEATPISTOL_PATH"
	ENV_MEAT_MODS = "MEATPISTOL_MODS"
)
