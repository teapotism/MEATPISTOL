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
	The gobyte tool converts a directory of files, excluding a blacklist,
	into a single golang source file containing data as byte arrays.
	Naming convention is such that any '.' are converted to '_':

		e.g. client.crt -> var client_crt func() []byte

	The file data in each byte array is compressed, which also provides
	a basic level of obscuring strings. When the function is invoked
	the data is decompressed and returned as a byte array for use.
*/
package main

import (
	"bytes"
	"compress/flate"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	humanize "github.com/dustin/go-humanize"
)

// regexp patterns of files to ignore
var blacklist = []string{
	"Makefile",
	"build",
	".*.go",
}

// flags / config
var (
	level = flate.BestCompression
	out   string
	pkg   string
	n     int
	q     bool
	v     bool
)

func main() {

	// parse flags
	flag.IntVar(&n, "n", 10, "bytes per line")
	flag.BoolVar(&q, "q", false, "quiet (no output)")
	flag.BoolVar(&v, "v", false, "verbose (show skipped files)")
	flag.StringVar(&out, "out", "gobyte.gen.go", "output file")
	flag.StringVar(&pkg, "pkg", "main", "package name")
	flag.Parse()

	// check args
	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "usage: %s [options] [file ..]\n", os.Args[0])
		flag.PrintDefaults()
		os.Exit(-1)
	}

	// create file, generate file list
	f, err := os.Create(out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	printf(true, "[!] output in '%s'\n", out)

	// iterate through file list
	s := fmt.Sprintf(header, pkg)
	for _, arg := range args {

		// expand arg using glob
		files, err := filepath.Glob(arg)
		if err != nil {
			log.Fatal(err)
		}

		// iterate over expanded files
		for _, in := range files {

			// define blacklist check
			blacklisted := func(s string) bool {
				for _, bl := range blacklist {
					if ok, _ := regexp.MatchString(bl, s); ok {
						printf(true, "[-] (skip) %s\n", in)
						return true
					}
				}
				return false
			}

			// check blacklist
			if blacklisted(in) {
				continue
			}

			// create stub for file's byte function
			name := strings.Replace(in, ".", "_", -1)
			name = strings.Replace(name, string(os.PathSeparator), "_", -1)
			s += fmt.Sprintf(fn_header, name)

			// convert file data into []byte
			data, err := ioutil.ReadFile(in)
			if err != nil {
				log.Fatal(err)
			}

			// compress data
			aLen := uint64(len(data))
			data = compress(data)
			bLen := uint64(len(data))

			// calculate compression factor
			p := float32(bLen) / float32(aLen) * 100
			printf(false, "[+] %s, %s (%.2f%% of %s)\n",
				in, humanize.Bytes(bLen), p, humanize.Bytes(aLen))

			// write compressed data to byte array
			for i, b := range data {
				if i%n == 0 {
					s += fn_nextLine
				}
				s += fmt.Sprintf("0x%02x, ", b)
			}

			// close function
			s += fn_footer
		}
	}

	// write to file
	f.Write([]byte(s))
}

// source file header
var header = `package %s

import (
	"bytes"
	"compress/flate"
	"io/ioutil"
)

`

// function header
var fn_nextLine = `
        `

var fn_header = `var %s = func() []byte {
    s, _ := ioutil.ReadAll(flate.NewReader(bytes.NewBuffer([]byte{`

var fn_footer = `
    })))
    return s
}

`

// wrapper print function to support quiet mode
func printf(verbose bool, format string, a ...interface{}) {
	if q || (verbose && !v) {
		return
	}
	fmt.Printf(format, a...)
}

// wrapper for data compression
func compress(b []byte) []byte {
	cipher := new(bytes.Buffer)
	w, _ := flate.NewWriter(cipher, level)
	w.Write(b)
	w.Close()
	return cipher.Bytes()
}

// wrapper for data decompression
func decompress(b []byte) []byte {
	src := bytes.NewBuffer(b)
	r := flate.NewReader(src)
	plain, _ := ioutil.ReadAll(r)
	r.Close()
	return plain
}
