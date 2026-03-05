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

package db

import (
	"io/ioutil"

	"github.com/ghodss/yaml"
	_ "github.com/lib/pq"
)

type Profile struct {
	Database string `json:"db"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Pass     string `json:"pass"`
	SSL      bool   `json:"ssl"`
}

type Config struct {
	s        string
	Name     string              `json:"name"`
	Schema   string              `json:"schema"`
	Profiles map[string]*Profile `json:"profiles"`
}

var Cfg Config

func (c *Config) String() string {
	data, _ := yaml.Marshal(&c)
	return string(data)
}

func (c *Config) Load(filename string) error {

	// read config file
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return err
	}
	c.s = string(data)

	// decode config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return err
	}

	return nil
}
