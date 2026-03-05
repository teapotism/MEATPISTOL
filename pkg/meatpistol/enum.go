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

//go:generate protoc ./meatpistol.proto --go_out=plugins=grpc:.

const (
	DefaultChunkSize int = 32 * 1024
)

const (

	// session
	UserKey    = "u"
	HostKey    = "h"
	VersionKey = "v"
	SessionKey = "s"

	// console
	PromptKey = "p"
	EchoKey   = "e"

	// streams
	ChannelReadKey  = "r"
	ChannelWriteKey = "w"

	// args
	ErrorKey    = "x"
	CommandKey  = "c"
	DurationKey = "d"
	ProcessKey  = "z"
	TimeKey     = "t"
	PathKey     = "a"
	FileKey     = "f"
)

const (
	_ uint32 = iota

	// session
	UserTag
	HostTag
	VersionTag
	SessionTag

	// console
	PromptTag
	EchoTag

	// timestamps
	StartedTag
	StoppedTag

	// streams
	ChannelReadTag
	ChannelWriteTag // used by commands.go

	// commands
	CommandTag

	// args
	ErrorTag
	InputTag
	DurationTag
	ProcessTag
	TimeTag
	PathTag
	FileTag
)

// Implant Command List
const (
	_ uint32 = iota
	CmdSleep
	CmdExecute
	CmdProcess
	CmdGetFile
	CmdPutFile
	CmdDownloadFile
	CmdConnect
	CmdDisconnect
	CmdIsConnected
	CmdChannelAttach
)
