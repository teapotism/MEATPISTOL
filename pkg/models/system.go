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
	"fmt"
	"strconv"
	"strings"

	"github.com/sfdcsec/pkg/log"
	"github.com/sfdcsec/pkg/sys"
)

// Universal Principal Name (user@host)
type UPN struct {
	User string `json:"user_name"`
	Host string `json:"host_name"`
}

// Socket Address (IP)
type SockAddr struct {
	IP   string `json:"sock_ip"`
	Port int    `json:"sock_port"`
}

// Test equality between two upns.
func (u *UPN) Equals(o UPN) bool {
	return u.User == o.User && u.Host == o.Host
}

// Human readable UPN format.
func (u *UPN) String() string {
	null := "<unknown>"
	user := u.User
	host := u.Host

	// handle both null
	if user == "" && host == "" {
		return ""
	}

	// handle user null
	if user == "" {
		user = null
	}

	// handle host null
	if host == "" {
		host = null
	}

	return fmt.Sprintf("%s@%s", user, host)
}

// Queries system to determine current UPN.
func QueryUPN() UPN {

	u, err := sys.User()
	if err != nil {
		log.WithError(err).Debug("QueryUPN")
	}

	h, err := sys.Host()
	if err != nil {
		log.WithError(err).Debug("QueryUPN")
	}

	return UPN{
		User: u,
		Host: h,
	}
}

// Converts UPN string format to UPN.
func StringToUPN(s string) (u UPN) {
	null := "<unknown>"
	tokens := strings.Split(s, "@")
	if len(tokens) > 0 && tokens[0] != null {
		u.User = tokens[0]
	}
	if len(tokens) > 1 && tokens[1] != null {
		u.Host = tokens[1]
	}
	return
}

// Test equality between two socket addresses.
func (s *SockAddr) Equals(o SockAddr) bool {
	return s.IP == o.IP && s.Port == o.Port
}

// Human readable SockAddr format.
func (s *SockAddr) String() string {
	str := s.IP
	if s.Port > 0 {
		str += ":" + strconv.Itoa(s.Port)
	}
	return str
}

// Converts SockAddr string format to SockAddr.
func StringToSockAddr(str string) (s SockAddr) {
	i := strings.LastIndex(str, ":")
	if i < 0 {
		s.IP = str
	} else {
		s.IP = str[:i]
		s.Port, _ = strconv.Atoi(str[i+1:])
	}
	return
}
