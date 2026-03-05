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

package config

import (
	"io/ioutil"
	"strings"

	"github.com/ghodss/yaml"
)

type Config struct {
	s      string
	Server ServerConfig      `json:"mpfd"`
	Slack  SlackConfig       `json:"slack"`
	Google GoogleConfig      `json:"google"`
	Amazon AmazonConfig      `json:"amazon"`
	Images map[string]string `json:"images"`
}

type ServerConfig struct {
	Debug bool `json:"debug"`
}

type SlackConfig struct {
	Channel        string `json:"channel"`
	CredentialFile string `json:"credential_file"`
}

type GoogleConfig struct {
	Folder         string `json:"folder"`
	CredentialFile string `json:"credential_file"`
}

type AmazonConfig struct {
	InstanceType   string `json:"instance_type"`
	InstanceGroup  string `json:"instance_group"`
	CredentialFile string `json:"credential_file"`
}

func (c *Config) String() string {
	data, _ := yaml.Marshal(&c)
	return strings.TrimSpace(string(data))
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

func (c *Config) Save(filename string) error {

	// encode config
	data, err := yaml.Marshal(&c)
	if err != nil {
		return err
	}

	// write config file
	if err := ioutil.WriteFile(filename, data, 0644); err != nil {
		return err
	}

	return nil
}
