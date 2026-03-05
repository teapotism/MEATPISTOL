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
The gofuscate tool takes a golang source directory and converts all string
literals to decode function calls with the encoded string data.

e.g. it will turn this 		grpc.Dial("127.0.0.1:443")
     into something like    grpc.Dial("\x00")
*/
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/ioutil"
	"log"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	FlagDecode bool
	FlagFile   bool
)

func main() {
	flag.BoolVar(&FlagFile, "f", false, "Process single file instead.")
	flag.BoolVar(&FlagDecode, "d", false, "De-gofuscate the files")
	rand.Seed(time.Now().UnixNano())
	flag.Parse()
	args := flag.Args()

	if len(args) != 1 {
		fmt.Printf("usage: %s <dir>\n", os.Args[0])
		flag.PrintDefaults()
		return
	}
	p := args[0]

	if FlagFile {
		if FlagDecode {
			fmt.Printf("defuscating '%s'\n", p)
			Defuscate(p)
		} else {
			fmt.Printf("gofuscating '%s'\n", p)
			gofuscate(p)
		}
	} else {
		walkDir(p)
		fmt.Printf("done.\n")
	}
}

var tag = `// WARNING: This file is gofuscated. Run gofuscate -d to decode strings.`

var template = `
func gofuscate_decode(k rune, b []rune) string {
	for i, _ := range b {
		b[i] ^= k
		k ^= b[i]
	}
	q := string(0x22)
	s, _ := strconv.Unquote(q + string(b) + q)
	return s
}
`

func gofuscate_decode(k rune, b []rune) string {
	for i, _ := range b {
		b[i] ^= k
		k ^= b[i]
	}
	q := string(0x22)
	s, _ := strconv.Unquote(q + string(b) + q)
	return s
}

func Defuscate(filename string) error {

	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return err
	}

	s := gofuscate_reverse(string(data))

	if FlagFile {
		fmt.Printf("%s\n", s)
	} else {
		if err := ioutil.WriteFile(filename, []byte(s), 0644); err != nil {
			return err
		}
	}

	return nil
}

func gofuscate_reverse(s string) string {

	re, err := regexp.Compile("gofuscate_[^}]*}\\)")
	if err != nil {
		log.Fatal(err)
	}
	data := []byte(s)

	// apply regex rule to data
	data = re.ReplaceAllFunc(data, func(b []byte) []byte {
		str := string(b)

		// extract key
		begin := strings.IndexRune(str, '(')
		end := strings.IndexRune(str, ',')
		k, _ := strconv.Atoi(str[begin+1 : end])

		// strip everything but rune data
		str = str[strings.IndexRune(str, '{')+1:]
		runes := strings.Split(str, ",")

		// decode / convert runes
		cipher := make([]rune, 0)
		for _, rs := range runes {
			rs = strings.Replace(rs, "0x", "", -1)
			rs = strings.Trim(rs, " })")
			if rs == "" {
				continue
			}
			r, _ := strconv.ParseUint(rs, 16, 16)
			cipher = append(cipher, rune(r))
		}

		str = gofuscate_decode(rune(k), cipher)

		return []byte(strconv.Quote(str))
	})

	s = strings.Replace(string(data), tag, "", -1)
	return strings.TrimSpace(s)
}

func gofuscate(filename string) error {

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, nil, 0)
	if err != nil {
		log.Print(err)
		return err
	}

	ast.Walk(new(StringObfuscator), file)

	w := new(bytes.Buffer)
	fmt.Fprintln(w, tag)
	printer.Fprint(w, fset, file)

	if FlagFile {
		fmt.Printf("%s\n", string(w.Bytes()))
	} else {
		if err := ioutil.WriteFile(filename, w.Bytes(), 0644); err != nil {
			return err
		}
	}

	return nil
}

// cat testdata/*.go | grep package | uniq | cut -d' ' -f2
func FindPkgName(p string) string {
	q := fmt.Sprintf("cat %s/*.go | grep package | cut -d' ' -f2 | uniq", p)
	cmd := exec.Command("/bin/bash", "-c", q)
	out, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}
	return string(bytes.TrimSpace(out))
}

func walkDir(dir string) {
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {

		if err != nil {
			fmt.Printf("(%s) %s\n", path, err)
			return nil
		}

		name := info.Name()
		if info.IsDir() {

			fmt.Printf("> %s\n", path)
			f := filepath.Join(path, "gofuscate.gen.go")

			if FlagDecode {
				os.Remove(f)
				fmt.Printf("- %s\n", f)
			} else {
				pkg := FindPkgName(path)
				fmt.Printf("+ %s (%s)\n", f, pkg)
				gen_file(pkg, f)
			}

		} else if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "gen.go") {

			if IsGofuscated(path) {
				if FlagDecode {
					fmt.Printf("decode %s\n", path)
					Defuscate(path)
				} else {
					fmt.Printf("skipping %s\n", path)
				}
			} else {
				if FlagDecode {
					fmt.Printf("skipping %s\n", path)
				} else {
					fmt.Printf("encode %s\n", path)
					gofuscate(path)
				}
			}

		}
		return nil
	})
}

func IsGofuscated(filename string) bool {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}
	if bytes.Contains(data, []byte(tag)) {
		return true
	}
	return false
}

func gen_file(pkg string, filename string) {
	s := fmt.Sprintf(`package %s 

import (
	"strconv"
)
`, pkg)
	s += template
	ioutil.WriteFile(filename, []byte(s), 0644)
}

func gofuscate_encode(k rune, s string) string {
	cipher := fmt.Sprintf("gofuscate_decode(%d, []rune{", k)
	r := strings.NewReader(s)
	for {
		ch, _, err := r.ReadRune()
		if err != nil {
			break
		}
		cipher += fmt.Sprintf("0x%x,", ch^k)
		k ^= ch
	}

	cipher += "})"
	return cipher
}

type StringObfuscator struct{}

func (v *StringObfuscator) Visit(node ast.Node) ast.Visitor {
	switch n := node.(type) {
	case *ast.ImportSpec:
		return nil
	case *ast.BasicLit:
		if n.Kind == token.STRING {
			k := rand.Intn(65536)
			n.Value = gofuscate_encode(rune(k), n.Value[1:len(n.Value)-1])
		}
	}
	return v
}
