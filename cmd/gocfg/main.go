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
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/juju/errors"
)

var (
	tagOpen = regexp.MustCompile(`<meatpistol:(.*?)>`)

	tagClose = regexp.MustCompile(`</meatpistol:(.*?)>`)
)

type Block struct {
	Tag   string
	Lines []string
}

type Builder struct {
	Config  map[string]string `json:"config"`
	Modules []string          `json:"modules"`
}

func NewBuilder(filename string) (*Builder, error) {

	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	b := &Builder{}
	if err := json.Unmarshal(data, b); err != nil {
		return nil, err
	}

	return b, err
}

func (b *Builder) Configure(s string) string {
	return s
}

func (b *Builder) Imports() []string {
	var s []string
	for _, m := range b.Modules {
		s = append(s, fmt.Sprintf("\t\"github.com/sfdcsec/meatpistol/modules/%s\"", m))
	}
	return s
}

func (b *Builder) Register() []string {
	var s []string
	for _, m := range b.Modules {
		s = append(s, fmt.Sprintf("\t%s.Register()", strings.Replace(m, "-", "_", -1)))
	}
	return s
}

func (b *Builder) Process(blocks []*Block) {
	for _, block := range blocks {
		switch block.Tag {
		case "import":
			block.Lines = b.Imports()
			fmt.Printf("\tINJECT imports\n")
		case "cfg":
			for i, line := range block.Lines {
				for k, v := range b.Config {
					re := regexp.MustCompile(`\b` + k + `\b`)
					if re.MatchString(line) {
						idx := strings.Index(line, "=")
						if idx < 0 {
							continue
						}
						block.Lines[i] = fmt.Sprintf("%s%s", line[:idx+1], strconv.Quote(v))
						fmt.Printf("\tCONFIG %s=%s\n", k, v)
					}
				}
			}
		case "register":
			block.Lines = b.Register()
			fmt.Printf("\tINJECT register\n")
		}
	}
}

func Parse(r io.Reader) ([]*Block, error) {
	scanner := bufio.NewScanner(r)

	b := &Block{}
	var blocks []*Block
	re := tagOpen

	for scanner.Scan() {
		line := scanner.Text()

		match := re.FindStringSubmatch(line)
		b.Lines = append(b.Lines, line)

		if len(match) > 0 {

			if len(match) != 2 {
				return blocks, errors.New("multiple tags found")
			}

			if re == tagClose {
				b.Lines = b.Lines[:len(b.Lines)-1]
			}

			blocks = append(blocks, b)
			b = &Block{}

			if re == tagOpen {
				b.Tag = match[1]
				re = tagClose
			} else {
				b.Tag = ""
				b.Lines = append(b.Lines, line)
				re = tagOpen
			}
		}

	}

	if b.Tag != "" {
		return blocks, errors.New("expected close tag")
	}

	if err := scanner.Err(); err != nil {
		return blocks, err
	}

	blocks = append(blocks, b)

	return blocks, nil
}

func Output(w io.Writer, blocks []*Block) error {
	for _, b := range blocks {
		if _, err := w.Write([]byte(strings.Join(b.Lines, "\n") + "\n")); err != nil {
			return errors.Trace(err)
		}
	}
	return nil
}

func (b *Builder) ProcessFile(path string, info os.FileInfo, err error) error {

	if err != nil {
		fmt.Printf("%s\n", errors.ErrorStack(err))
		return nil
	}

	if path == "meat" {
		return nil
	}

	if info.IsDir() {
		return nil
	}

	f, err := os.Open(path)
	if err != nil {
		return errors.Trace(err)
	}

	blocks, err := Parse(f)
	f.Close()
	if err != nil {
		fmt.Printf("(%s) %s\n", path, errors.ErrorStack(err))
		return nil
	}

	if len(blocks) > 1 || verbose {
		fmt.Printf("+build (%d blocks) %s\n", len(blocks), path)
	}

	b.Process(blocks)

	f, err = os.Create(path)
	if err != nil {
		return errors.Trace(err)
	}

	if err := Output(f, blocks); err != nil {
		return errors.Trace(err)
	}

	return nil
}

func ProcessDir(path string) error {

	builder, err := NewBuilder(filepath.Join(path, "build.json"))
	if err != nil {
		return errors.Trace(err)
	}

	if err := filepath.Walk(path, builder.ProcessFile); err != nil {
		return errors.Trace(err)
	}

	return nil
}

var (
	verbose bool
)

func main() {

	flag.BoolVar(&verbose, "v", false, "verbose output")
	flag.Parse()

	if err := ProcessDir("."); err != nil {
		log.Fatal(errors.ErrorStack(err))
	}

}
