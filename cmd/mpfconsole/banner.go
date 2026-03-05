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

package main

import (
	"fmt"

	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/ttacon/chalk"
)

// Returns the welcome banner as a styled string.
func banner() string {
	a := chalk.Green.NewStyle()
	b := chalk.White.NewStyle().WithTextStyle(chalk.Bold)
	s := "\n" +
		"                        o          o          o          8\n" +
		"                        8                     8          8\n" +
		" ooYoYo. .oPYo. .oPYo. o8P .oPYo. o8  .oPYo. o8P .oPYo.  8\n" +
		" 8' 8  8 8oooo8 .oooo8  8  8    8  8  Yb..    8  8    8  8\n" +
		" 8  8  8 8.     8    8  8  8    8  8    'Yb.  8  8    8  8\n" +
		" 8  8  8 `Yooo' `YooP8  8  8YooP'  8  `YooP'  8  `YooP'  8\n" +
		"                           8                              \n" +
		"                           8                              \n\n"
	s = a.Style(s)
	s += b.Style(fmt.Sprintf(" + -- --={ mpfconsole %s }\n", mp.VersionID()))
	return s
}

// Returns the goodbye art as a styled string.
func farewell() string {
	r := chalk.Red.NewStyle()
	s := "\n" +
		" _ ________,               ,________ _\n" +
		" >`(==(----'   " + r.Style(".Goodbye.") + "   '----)==)`<\n" +
		"(__/~~`                         `~~\\__)\n\n"
	return s
}
