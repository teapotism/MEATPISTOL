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

package models

import (
	"bytes"
	"io/ioutil"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ghodss/yaml"

	"github.com/olekukonko/tablewriter"
	"github.com/sfdcsec/pkg/log"
	"github.com/sfdcsec/pkg/std"
)

// Module loading constants.
const (
	numWorkers       = 3
	moduleConfigFile = "meatpistol.yml"
)

// Manager for loading/accessing modules.
type ModuleManager struct {
	m     map[string]*Module
	stats ModuleStats
	sync.Mutex
}

// Meatpistol module load error.
type ScanError struct {
	Dir   string
	Error error
}

// Meatpistol module manager statistics.
type ModuleStats struct {
	LoadTime time.Duration
	Loaded   []string
	Errors   []*ScanError
}

// Global module manager.
var Modules = NewModuleManager()

// Meatpistol module information.
// This is parsed from the module's config file.
type Module struct {
	Dir         string
	Name        string
	Author      string            `json:"author"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Description string            `json:"description"`
	Core        bool              `json:"core"`
	OS          []string          `json:"os"`
	Arch        []string          `json:"arch"`
	Tags        []string          `json:"tags"`
	Sets        []string          `json:"sets,omitempty"`
	Gets        []string          `json:"gets,omitempty"`
	Signals     []string          `json:"signals,omitempty"`
	Handles     []string          `json:"handles,omitempty"`
	Depends     []string          `json:"depends,omitempty"`
	Output      map[string]string `json:"output,omitempty"`
	Options     Options           `json:"options,omitempty"`
}

// Instantiate a new module manager.
func NewModuleManager() *ModuleManager {
	return &ModuleManager{
		m: make(map[string]*Module, 0),
	}
}

// Load modules from a specified root directory.
// Ignores any directory not containing a module config file.
// Can be called multiple times to load modules from other paths.
func (m *ModuleManager) Scan(root string) (s ModuleStats) {

	// time loading operation
	start := time.Now()

	// create sync channels
	jobs := make(chan string, 32)
	mods := make(chan *Module, 8)
	errs := make(chan *ScanError, 8)

	// spawn workers
	for i := 0; i < numWorkers; i++ {
		go loaderBot(jobs, mods, errs)
	}

	// each directory in root path is a loading job
	dirs, err := std.ListDirs(root)
	if err != nil {
		log.WithError(err).Error("ModuleManager.Scan()")
	}

	// queue jobs for loader bots
	numJobs := len(dirs)
	for _, d := range dirs {
		jobs <- filepath.Join(root, d)
	}
	close(jobs)

	// handle returned errors / loaded modules
	for i := 0; i < numJobs; i++ {
		select {
		case mod := <-mods:
			m.Add(mod)
			s.Loaded = append(s.Loaded, mod.Name)
			m.stats.Loaded = append(m.stats.Loaded, mod.Name)
		case e := <-errs:
			if e == nil {
				continue // skipped module dir
			}
			s.Errors = append(s.Errors, e)
			m.stats.Errors = append(m.stats.Errors, e)
		}
	}
	close(mods)
	close(errs)

	// log loaded
	for _, name := range s.Loaded {
		log.Info("Module Load (" + name + ")")
	}

	// log errors
	for _, e := range s.Errors {
		log.WithError(e.Error).Error("Module Fail (" + e.Dir + ")")
	}

	// update manager stats
	delta := time.Since(start)
	m.stats.LoadTime += delta

	// update scan stats
	s.LoadTime = delta

	return
}

// Worker goroutine for processing module load jobs.
// Receives module directory, parses config file and returns Module object.
func loaderBot(jobs <-chan string, mods chan<- *Module, errs chan<- *ScanError) {
	for j := range jobs {
		dir := filepath.Base(j)

		// load module file data
		moduleFile := filepath.Join(j, moduleConfigFile)
		data, err := ioutil.ReadFile(moduleFile)
		if err != nil {
			log.Debug("Module Skip (" + dir + ")")
			errs <- nil
			continue
		}

		// parse data to return module or loading error
		m := new(Module)
		if err := yaml.Unmarshal(data, m); err != nil {
			errs <- &ScanError{
				Dir:   dir,
				Error: err,
			}
			continue
		}

		// add module to manager
		m.Dir = j
		m.Name = filepath.Base(j)
		mods <- m
	}
}

// Thread-safe helper to add new module to manager.
func (m *ModuleManager) Add(mod *Module) {
	m.Lock()
	defer m.Unlock()
	m.m[mod.Name] = mod
}

// Retrieve module from manager.
func (m *ModuleManager) Get(k string) *Module {
	m.Lock()
	defer m.Unlock()
	mod, _ := m.m[k]
	return mod
}

// Remove all loaded modules and stats.
func (m *ModuleManager) Clear() {
	m.Lock()
	defer m.Unlock()
	m.m = make(map[string]*Module, 0)
	m.stats = ModuleStats{}
}

// Retrieve module loading stats.
func (m *ModuleManager) Stats() ModuleStats {
	m.Lock()
	defer m.Unlock()
	return m.stats
}

// Returns list of all module names, sorted lexigraphically.
func (m *ModuleManager) Keys() []string {
	m.Lock()
	defer m.Unlock()
	mods := make([]string, 0)
	for k, _ := range m.m {
		mods = append(mods, k)
	}
	sort.Strings(mods)
	return mods
}

// Presents module info summary in a human readable string.
func (m *Module) String() string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	delim := ", "
	table.AppendBulk([][]string{
		{showKey("name"), m.Name},
		{showKey("author"), m.Author},
		{showKey("created"), showDate(m.CreatedAt)},
		{showKey("updated"), showDate(m.UpdatedAt)},
		{showKey("desc"), m.Description},
		{showKey("os"), strings.Join(m.OS, delim)},
		{showKey("arch"), strings.Join(m.Arch, delim)},
		{showKey("core"), showCond(m.Core, "yes", "no")},
		{showKey("tags"), strings.Join(m.Tags, delim)},
		{showKey("sets"), strings.Join(m.Sets, delim)},
		{showKey("gets"), strings.Join(m.Gets, delim)},
		{showKey("signals"), strings.Join(m.Signals, delim)},
		{showKey("handles"), strings.Join(m.Handles, delim)},
		{showKey("depends"), strings.Join(m.Depends, delim)},
	})
	table.Render()
	s := w.String() + m.Options.String()
	return s
}

// Presents list of modules in a human readable table.
func TableModules(mods []*Module) string {
	w := new(bytes.Buffer)
	table := tablewriter.NewWriter(w)
	table.SetRowLine(true)
	table.SetHeader([]string{
		showHeader("name"),
		showHeader("tags"),
		showHeader("description"),
	})
	for _, m := range mods {
		table.Append([]string{
			m.Name,
			strings.Join(m.Tags, ","),
			m.Description,
		})
	}
	table.Render()
	return strings.TrimSpace(w.String())
}

// Returns 'n' most recent modules.
func ModulesByLimit(n int) (mods []*Module, err error) {

	// first create slice of all modules
	for _, m := range Modules.m {
		mods = append(mods, m)
	}
	if len(mods) == 0 {
		return nil, nil
	}

	// sort based on updated_at
	sort.Slice(mods, func(i, j int) bool {
		if mods[i].UpdatedAt == mods[j].UpdatedAt {
			return mods[i].Name > mods[j].Name
		}
		return mods[i].UpdatedAt.Before(mods[j].UpdatedAt)
	})

	// clamp n within mods slice
	if n >= len(mods) {
		n = len(mods)
	}

	return mods[:n], nil
}
