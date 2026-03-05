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

import (
	"sort"
	"strings"
	"sync"

	"github.com/juju/errors"

	"github.com/chzyer/readline"
	"github.com/sfdcsec/pkg/log"
)

var (
	textSep = "|"
	T       = NewTree()
)

// Custom types.
type PcInterface readline.PrefixCompleterInterface
type nodeType int

// Node types.
const (
	nodeText nodeType = iota
	nodeRequired
	nodeOptional
	nodeHidden
)

// Command tree for meatpistol console commands.
// Allows registration of commands using a simple syntax
// to provide contextual information for input validation.
//
// Basic Syntax:
// 	text 	- text node used to logically group commands
// 	<key>	- argument node that must be present
// 	[key]	- optional node that may or may not be present
// 	{key}	- hidden node that is added after input
//
// Argument Modifiers: (can be used with either required/optional)
// 	<arg>...  	- join's all remaining fields into arg
// 	<arg>:list  - arg uses registered dynamic func with key 'list'
//
// Examples:
//  help
//  ping {ts}
//  show blueprints [name]:blueprints
//  set <key>:keys <value>
//
type Tree struct {
	root     *Node
	pc       *readline.PrefixCompleter
	commands map[string]string
	dynamics map[string]DynamicFunc
	handlers map[string]HandlerFunc
	fallback DynamicFuncBuilder
	sync.Mutex
}

// Individual node in command tree. Stores contextual information
// used for constructing auto completer and validating parameters.
type Node struct {
	Type     nodeType
	Text     string
	Dynamic  string
	Prefix   string
	Suffix   string
	Join     bool
	Cmd      string
	Children map[string]*Node
}

// Create new command tree containing only the root node.
func NewTree() *Tree {
	n, _ := NewNode("")
	t := &Tree{
		root:     n,
		pc:       readline.PcItem(""),
		commands: map[string]string{Default: ""},
		dynamics: make(map[string]DynamicFunc, 0),
		handlers: make(map[string]HandlerFunc, 0),
	}
	t.Dynamic(Default, func(string) []string { return nil })
	t.Handler(Default, func(interface{}, Args) error { return nil })
	return t
}

// Traverse the command tree, generating a path to every
// leaf node. This path is built using the String() for
// each node, effectively generating a usage display of
// every registered command.
func (t *Tree) String() string {

	// create path channel and visit every node
	path := make(chan string, 1)
	go t.root.Visit("", path)

	// receive paths from leaf nodes
	s := make([]string, 0)
	for p := range path {
		s = append(s, p)
	}

	// sort paths lexically and return
	sort.Strings(s)
	return strings.Join(s, "\n")
}

// Returns internal completer.
func (t *Tree) Completer() *readline.PrefixCompleter {
	return t.pc
}

// Returns readline completer's tree.
func (t *Tree) Usage() string {
	return "Commands:\n" + strings.TrimSpace(t.pc.Tree(""))
}

// Assign dynamic completer to specified key.
func (t *Tree) Dynamic(k string, fn DynamicFunc) {
	t.Lock()
	defer t.Unlock()
	t.dynamics[k] = fn
}

// Assign fallback function to handle keys with no assigned completer.
func (t *Tree) DynamicFallback(fn DynamicFuncBuilder) error {
	t.Lock()
	defer t.Unlock()
	t.fallback = fn
	return nil
}

// Query dynamic function to receive possible completions.
func (t *Tree) Query(k string) []string {

	// if an explicit dynamic is provided, use that
	q, ok := t.dynamics[k]
	if ok {
		return q(k)
	}

	// otherwise attempt to use fallback
	if t.fallback != nil {
		return t.fallback(k)("")
	}

	log.Debugf("unhandled dynamic: %s", k)
	return nil
}

// Assign a handler function to a command.
func (t *Tree) Handler(cmd string, fn HandlerFunc) {
	t.Lock()
	defer t.Unlock()

	// sanity check that the cmd is valid
	if _, ok := t.commands[cmd]; !ok {
		log.Debugf("unhandled command: %s", cmd)
		return
	}

	t.handlers[cmd] = fn
}

// Register new command using syntax described above.
func (t *Tree) Register(cmd string, s string) error {

	// start at root node
	r := t.root
	t.commands[cmd] = s
	nodes := make([]*Node, 0)

	// skip for default node
	if cmd == Default {
		return nil
	}

	// iterate through fields in command string
	for _, f := range strings.Fields(s) {

		// generate new node for current field
		n, _ := NewNode(f)
		nodes = append(nodes, n)

		// add/move to child as new root
		r = r.AddChild(n)
	}

	// store command handler in leaf node
	r.Cmd = cmd

	// update auto-completer with command path
	t.pc_push(nodes)

	return nil
}

// Traverse command tree to convert input into parameters
// and validate command structure, then invoke handler.
func (t *Tree) Invoke(i interface{}, s string) error {

	// convert input to fields
	fields := strings.Fields(s)

	// start at root node
	n := t.root

	// create map to hold parameter values
	m := make(map[string]string, 0)
	m[RawInput] = s

	// track path taken through tree
	p := ""

	for n != nil {

		// retrieve next field, if there is one
		f := ""
		if len(fields) > 0 {
			f = fields[0]
		}

		// update path with current node
		nodeStr := n.String()
		if len(nodeStr) > 0 {
			p += nodeStr + " "
		}

		// traverse to next node, if one exists
		next, err := n.Next(f)
		if err != nil {
			return errors.Trace(err)
		}

		// handle leaf node - exit condition
		if next == nil {

			// it's an error to have extra input fields
			if len(fields) != 0 {
				return errors.New(p)
			}

			// invoke command handler with parameter map
			handle, ok := t.handlers[n.Cmd]
			if !ok {
				handle = t.handlers[Default]
			}

			if err := handle(i, m); err != nil {
				return errors.Trace(err)
			}

			return nil
		}

		// handle next node
		n = next
		switch n.Type {
		case nodeText:
		case nodeRequired:

			// validate that required parameters are present
			if len(f) == 0 {
				return errors.New("required parameter missing")
			}
			fallthrough

		case nodeHidden:
			fallthrough

		case nodeOptional:

			// fold remaining fields into parameter, if required
			if n.Join {
				m[n.Alias()] = strings.Join(fields, " ")
				fields = nil
			} else {
				// set value provided for parameter
				m[n.Alias()] = f
			}
		}

		// pop current field
		if len(fields) > 0 {
			fields = fields[1:]
		}
	}

	// shouldn't ever get here
	return errors.New("unexpected end of path")
}

// Takes nodes generated during registration and uses them
// to update the readline auto-completer as required.
func (t *Tree) pc_push(nodes []*Node) {

	// iterate through nodes, starting at root completer
	var r PcInterface = t.pc
	for _, n := range nodes {

		// for completion we only care about text nodes
		// and argument nodes that use dynamic functions
		switch n.Type {
		case nodeHidden:
		case nodeText:
			for _, alias := range n.Aliases() {
				r = t.pc_child(r, readline.PcItem(alias))
			}
		case nodeRequired:
			fallthrough
		case nodeOptional:

			// it's possible to traverse multiple dynamic
			// completion nodes, so continue after adding
			if len(n.Dynamic) > 0 {

				// use closure for nodes completer to allow
				// resolution of correct completer to happen later
				// TODO(ceyx) there has to be a better way to do this...
				fn := func(k string) func(string) []string {
					return func(s string) []string {
						return T.Query(k)
					}
				}(n.Dynamic)

				r = t.pc_child(r, readline.PcItemDynamic(fn))
				continue
			}

			// we don't auto-complete past a variable
			// parameter so now we return at this point.
			return
		}
	}
}

// Helper function to add new child to readline prefix completer.
// Returns the newly added child, or existing one if present.
func (t *Tree) pc_child(pc PcInterface, child PcInterface) PcInterface {

	// fetch current children
	children := pc.GetChildren()

	// if child already exists, then return it
	for _, c := range children {
		if string(c.GetName()) == string(child.GetName()) {
			return c
		}
	}

	// otherwise add the child and update the completer
	children = append(children, child)
	pc.SetChildren(children)
	return child
}

// Create new node, parsing it from command string field.
func NewNode(s string) (*Node, error) {
	n := &Node{
		Children: make(map[string]*Node, 0),
		Cmd:      Default,
	}

	// handle empty string
	if len(s) == 0 {
		return n, errors.New("node empty string")
	}

	// determine node type based on prefix
	prefix := string(s[0])
	switch prefix {
	case "<":
		n.Prefix = prefix
		n.Suffix = ">"
		n.Type = nodeRequired
	case "[":
		n.Prefix = prefix
		n.Suffix = "]"
		n.Type = nodeOptional
	case "{":
		n.Prefix = prefix
		n.Suffix = "}"
		n.Type = nodeHidden
	default:
		n.Type = nodeText
		n.Text = s
		return n, nil
	}

	// determine node text
	i := strings.Index(s[1:], n.Suffix)
	if i < 0 {
		return n, errors.New("node suffix not found")
	}
	n.Text = s[1 : i+1]
	s = s[i+2:]

	// determine dynamic / join argument modifiers
	if strings.HasPrefix(s, ":") {
		n.Dynamic = s[1:]
		n.Suffix += ":" + n.Dynamic //"*"
	} else if strings.HasPrefix(s, "...") {
		n.Suffix = "..." + n.Suffix
		n.Join = true
	}

	return n, nil
}

// Returns first alias of the node.
func (n *Node) Alias() string {
	if len(n.Text) == 0 {
		return ""
	}
	return strings.Split(n.Text, textSep)[0]
}

// Returns node aliases in a slice.
func (n *Node) Aliases() []string {
	return strings.Split(n.Text, textSep)
}

// Returns usage string of the current node.
func (n *Node) String() string {
	if n.Type == nodeHidden {
		return ""
	}
	return n.Prefix + n.Alias() + n.Suffix
}

// Matches text against all possible aliases.
func (n *Node) Match(s string) bool {
	text := strings.Split(n.Text, textSep)
	for _, t := range text {
		if t == s {
			return true
		}
	}
	return false
}

// Finds matching child, alias aware.
func (n *Node) MatchChildren(s string) *Node {
	for _, c := range n.Children {
		if c.Match(s) {
			return c
		}
	}
	return nil
}

// Adds command node child, if it doesn't already exist.
func (n *Node) AddChild(c *Node) *Node {
	child, ok := n.Children[c.Text]
	if !ok {
		n.Children[c.Text] = c
		return c
	}
	return child
}

func (n *Node) IsRoot() bool {
	return n.Text == ""
}

// Visit every path in the command tree.
// Each leaf node will pass the traversed command node
// usage path string to into the 'path' channel.
func (n *Node) Visit(p string, path chan string) {

	// update path string
	nodeStr := n.String()
	if len(nodeStr) > 0 {
		p += nodeStr + " "
	}

	// handle exit condition
	if len(n.Children) == 0 {
		path <- p
	}

	// visit each child
	for _, c := range n.Children {
		c.Visit(p, path)
	}

	// if this is the root node then close channel
	if n.IsRoot() {
		close(path)
	}
}

// Retrieve the next valid node for the input string.
//
// The only branching present in the command tree is
// based on initial text nodes, so it first follows
// every text node that's present in the input string.
//
// When it fails to match an input field to a text
// node then it will begin traversing to the child.
// This works because after the first non-text node
// there should only be single child nodes until
// a leaf node is reached.
//
// The leaf node will return nil, ending the traversal.
func (n *Node) Next(s string) (*Node, error) {

	// follow text nodes that match input fields
	if c := n.MatchChildren(s); c != nil {
		return c, nil
	}

	// if we're the root node and we didn't match any nodes
	// then it's a completely invalid command
	if n.IsRoot() {
		return nil, errors.New("invalid command")
	}

	// otherwise we've reached parameters so move to child
	// sanity check there is only one path for these nodes
	if len(n.Children) > 1 {
		return nil, errors.New("ambiguous command path")
	}

	// following only path
	for _, c := range n.Children {
		return c, nil
	}

	// we reached the leaf node
	return nil, nil
}
