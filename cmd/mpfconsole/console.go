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
	"io"
	"os"
	"syscall"

	"github.com/chzyer/readline"
	"github.com/sfdcsec/meatpistol/pkg/command"
	"github.com/sfdcsec/pkg/log"
	"github.com/ttacon/chalk"
)

// Console is a readline wrapper, abstracting console state
// and providing functionality to simplify console handling.
type Console struct {
	rl       *readline.Instance
	oldState *readline.State
	Errors   chan error
	Lines    chan string
	histfile string
	prompt   string
	done     chan bool
}

// Construct a new console instance (should only be one).
func NewConsole(histfile string, prompt string) (*Console, error) {

	// create readline instance
	rl, err := newReadline(histfile, prompt)
	if err != nil {
		return nil, err
	}

	// create console
	c := &Console{
		rl:       rl,
		Lines:    make(chan string, 3),
		Errors:   make(chan error, 1),
		prompt:   prompt,
		histfile: histfile,
	}

	return c, nil
}

func newReadline(histfile string, prompt string) (*readline.Instance, error) {
	rl, err := readline.NewEx(&readline.Config{
		Prompt:          prompt,
		HistoryFile:     histfile,
		AutoComplete:    command.T.Completer(),
		InterruptPrompt: "^C",
		EOFPrompt:       "EOF",
		//Listener:        readline.FuncListener(listen),
	})
	// rl.ResetHistory()
	return rl, err
}

// Close the console and break out of the read loop.
func (c *Console) Close() error {
	c.rl.SetPrompt("")
	if err := c.rl.Close(); err != nil {
		log.Errorf("console: %s", err)
	}
	c.rl.Refresh()
	return nil
}

func (c *Console) Run(done chan bool) {
	c.done = done
	go c.ReadLoop()
}

// Release control over terminal, entering RAW mode.
func (c *Console) Release() error {

	// clean current buffer
	t := c.rl.Terminal
	o := c.rl.Operation
	o.Clean()
	t.KickRead()
	t.ExitRawMode()

	// close readline console
	if err := c.Close(); err != nil {
		return err
	}

	// remember old state
	var err error
	c.oldState, err = readline.MakeRaw(0)
	if err != nil {
		return err
	}

	// nuke stdin
	//os.Stdin = os.NewFile(uintptr(syscall.Stdin), "/dev/stdin")

	return nil
}

// Recover control over terminal, exiting RAW mode.
func (c *Console) Recover() error {

	// recover
	//o := c.rl.Operation
	//t := c.rl.Terminal
	//o.Refresh()
	//t.EnterRawMode()

	// restore from old state
	if err := readline.Restore(0, c.oldState); err != nil {
		return err
	}

	// nuke stdin
	os.Stdin = os.NewFile(uintptr(syscall.Stdin), "/dev/stdin")

	// open console again
	rl, err := newReadline(c.histfile, c.prompt)
	if err != nil {
		return err
	}
	c.rl = rl

	// start read loop?
	go c.ReadLoop()

	c.rl.Refresh()

	return nil
}

// Implement io.Writer interface.
func (c *Console) Write(b []byte) (int, error) {
	return c.rl.Write(b)
}

// Standard printf but to the console output.
func (c *Console) Printf(format string, a ...interface{}) {
	s := fmt.Sprintf(format, a...)
	c.Write([]byte(s))
}

// Clears current console screen.
func (c *Console) Clear() {
	c.Write([]byte("\033[H"))
	c.rl.Refresh()
}

// Print list of commands, based on the current completer.
func (c *Console) Usage() {
	style := chalk.White.NewStyle().WithTextStyle(chalk.Bold)
	c.Printf("%s", style.Style(command.T.Usage()))
}

// Ask the user to confirm an action, returning their selection.
func (c *Console) ConfirmDialog() bool {
	p := c.Prompt()
	resp, err := c.rl.ReadPassword("Are you sure? [y/N]: ")
	var result bool
	if err != nil || len(resp) < 1 {
		result = false
	} else {
		result = resp[0] == 'y' || resp[0] == 'Y'
	}
	c.rl.SetPrompt(p)
	return result
}

// Returns the current prompt in use by the console.
func (c *Console) Prompt() string {
	return c.prompt
}

// Sets a new console prompt and refreshes the display.
func (c *Console) SetPrompt(s string) {
	c.prompt = s
	c.rl.SetPrompt(s)
	c.rl.Refresh()
}

// Loop for reading lines from readline lib and passing them
// them into the Console line channel. These lines are then
// processed by mpfconsole's client loop.
func (c *Console) ReadLoop() {

	// notify on exit
	log.Debug("readloop: enter")
	defer func() {
		log.Debug("readloop: exit")
		c.done <- true
	}()

	// readline loop
	for {
		line, err := c.rl.Readline()
		switch err {
		case nil:
			c.Lines <- line
		case io.EOF:
			log.Debug("readline eof")
			return
		case readline.ErrInterrupt:
			log.Debug("readline interrupt")
		default:
			log.Debug("readline: %s", err)
			c.Errors <- err
			return
		}
	}
}

// Helper function to demonstrate possible console colors.
func (c *Console) TestColors() {
	s := "0123456789abcdefghijklmnopqrstuvqxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	colors := []chalk.Color{
		chalk.Red, chalk.Green, chalk.Yellow, chalk.Blue,
		chalk.Magenta, chalk.Cyan, chalk.White,
	}
	styles := []chalk.TextStyle{
		{}, chalk.Bold, chalk.Dim,
	}
	for _, color := range colors {
		for _, style := range styles {
			c.Printf(color.NewStyle().WithTextStyle(style).Style(s) + "\n")
		}
	}
}
