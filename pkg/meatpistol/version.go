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

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

var (
	MajorVersion string = "0"
	MinorVersion string = "7"
	PatchVersion string = "0"
	CommitHash   string
	BuildCount   string
	BuildTime    string
)

func Version() string {
	return fmt.Sprintf("%s version %s %s",
		filepath.Base(os.Args[0]),
		VersionID(),
		fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
	)
}

func VersionID() string {
	v := fmt.Sprintf("%s.%s.%s", MajorVersion, MinorVersion, PatchVersion)
	h := fmt.Sprintf("+%s", CommitHash)
	b := fmt.Sprintf("build %s, %s", BuildCount, BuildTime)
	s := v
	if len(CommitHash) > 0 {
		s += h
	}
	if len(BuildCount) > 0 {
		s += " " + b
	}
	return s
}
