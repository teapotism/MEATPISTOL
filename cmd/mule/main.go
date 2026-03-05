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
	"flag"
	"fmt"
	"io/ioutil"
	"os"

	"github.com/sfdcsec/pkg/mule"
)

var (
	flagDelete bool
	flagStatus bool
	flagFile   string
)

func main() {

	flag.BoolVar(&flagDelete, "rm", false, "remove mule from file")
	flag.StringVar(&flagFile, "f", "", "json mule data file")
	flag.Parse()
	args := flag.Args()

	if len(args) != 1 {
		fmt.Printf("usage: %s <bin_file>\n", os.Args[0])
		flag.PrintDefaults()
		return
	}

	// load file
	file := args[0]
	b, err := mule.Load(file, mule.MAGIC)

	if flagFile != "" {

		data, err := ioutil.ReadFile(flagFile)
		if err != nil {
			fmt.Printf("%s\n", err)
			return
		}

		if err := mule.Save(file, data, mule.MAGIC); err != nil {
			fmt.Printf("%s\n", err)
			return
		}

	} else if flagDelete {

		if err := mule.Save(file, nil, nil); err != nil {
			fmt.Printf("%s\n", err)
			return
		}

	} else {

		if err != nil {
			fmt.Printf("error: %s\n", err)
			return
		}

		fmt.Printf("%s", string(b))
	}
}
