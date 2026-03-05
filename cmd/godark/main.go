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

/*
	The godark tool takes a compiled golang binary (or indeed any kind of file)
	and mangles sequences of bytes that are matched by series of regex patterns.
	After matching a sequence it is overwritten using a new random byte sequence
	of the same length.

	e.g. using pattern, github[[:word]\.\\/ ]*
		 we match a golang import string "github.com/sfdcsec/meatpistol"
		 after masking it could become,  "NtzToSnB%mTsrTfe*CmMGP931@MpH1

		 >> Rule #01: github[[:word:]\.\\/ ]*
		 [00001] (0.00%) patching 'github.com/sfdcsec/meatpistol'

	The masked bytes are any value between 0-255, so it's likely unprintable
	characters will make it harder to know the original string's length.

	Regex patterns are provided one per line in the input file.
*/
package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"math/rand"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

type stats struct {
	name  string
	count int
	bytes int
}

var (
	v         bool
	q         bool
	ruleFile  string
	srcFile   string
	dstFile   string
	total     stats
	ruleStats = make(map[string]stats)
)

func main() {
	rand.Seed(time.Now().UnixNano())

	// parse flags
	flag.StringVar(&ruleFile, "rules", "rules.drk", "input file containing regex patterns")
	flag.StringVar(&srcFile, "in", "", "source file to darken")
	flag.StringVar(&dstFile, "out", "dark.out", "darkened output file")
	flag.BoolVar(&q, "q", false, "quiet (no output)")
	flag.BoolVar(&v, "v", false, "verbose (display all matches)")
	flag.Parse()

	// sanity check we were given a file
	//args := flag.Args()
	if srcFile == "" {
		fmt.Fprintf(os.Stderr, "usage: %s [options]\n", os.Args[0])
		flag.PrintDefaults()
		os.Exit(-1)
	}

	// read input file data
	data, err := ioutil.ReadFile(srcFile)
	if err != nil {
		log.Fatal(err)
	}
	totalRaw := len(data)

	// read godark rule list
	ruleFile, err := ioutil.ReadFile(ruleFile)
	if err != nil {
		log.Fatal(err)
	}
	rules := strings.Split(string(ruleFile), "\n")

	// validate rules
	count := len(rules)
	ignored := 0
	for i := 0; i < len(rules); {
		r := rules[i]

		// is this rule commented out?
		if len(r) < 1 || r[0] == '#' {

			// remove rule from list
			rules[i] = rules[len(rules)-1]
			rules = rules[:len(rules)-1]

			// hacky method of determining if this is an ignored
			// rule or just a blank line or comment, no judgement!
			if len(r) > 1 && r[1] != ' ' {
				ignored += 1
			} else {
				count -= 1
			}

			// don't increment if we've just swapped items
			continue
		}

		i += 1
	}

	// sort rules so mangling is deterministic
	// it also makes it easier to search output
	sort.Strings(rules)

	// display rule stats
	printf(false, "Applying %d rules. (%d total, %d ignored)\n",
		len(rules), count, ignored)

	// match rules to input data
	for i, rule := range rules {

		// compile rule's regex
		printf(true, ">> Rule #%02d: %s\n", i+1, rule)
		re, err := regexp.Compile(rule)
		if err != nil {
			log.Fatal(err)
		}

		// apply regex rule to data
		data = re.ReplaceAllFunc(data, func(b []byte) []byte {

			// update rule stats
			s := ruleStats[rule]
			s.count += 1
			s.bytes += len(b)
			ruleStats[rule] = s

			// update total stats
			total.count += 1
			total.bytes += len(b)

			// display running stat totals
			percent := float32(total.bytes) / float32(totalRaw) * 100.0
			printf(true, "[%05d] (%2.2f%%) patching '%s'\n",
				total.count, percent, strip(b))

			// mangle matched bytes
			m := mask(b)

			return m
		})
	}

	// create slice of rule stats
	list := make([]stats, 0)
	for _, rule := range rules {
		s := ruleStats[rule]
		s.name = rule
		list = append(list, s)
	}

	// sort stats based on total bytes
	sort.Slice(list, func(i, j int) bool {
		return list[i].bytes >= list[j].bytes
	})

	// display rule stats
	percent := float32(total.bytes) / float32(totalRaw) * 100.0
	printf(false, "\nTOTAL   %8d bytes, %5d matches  (%2.2f%% of file)\n\n",
		total.bytes, total.count, percent)
	for _, s := range list {
		percent := float32(s.bytes) / float32(total.bytes) * 100.0
		printf(false, "%05.2f%%  %8d bytes, %5d matches  %s\n",
			percent, s.bytes, s.count, s.name)
	}

	// write output file
	if err := ioutil.WriteFile(dstFile, data, 0755); err != nil {
		log.Fatal(err)
	}

	printf(true, "done.")
}

// wrapper print function to support quiet mode
func printf(verbose bool, format string, a ...interface{}) {
	if q || (verbose && !v) {
		return
	}
	fmt.Printf(format, a...)
}

// generates random byte sequence of equal length to input
func mask(b []byte) []byte {
	for i, _ := range b {
		b[i] = byte(rand.Int() % 256)
	}
	return b
}

// strips control codes from string
func strip(b []byte) string {
	return strings.Map(func(r rune) rune {
		if r >= 32 && r != 127 {
			return r
		}
		return -1
	}, string(b))
}
