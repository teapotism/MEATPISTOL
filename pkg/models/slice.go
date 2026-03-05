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
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Currently only used by Blueprint model, string slice implements DB scan
// and value methods to allow string slices to be used in the postgres DB.

type StringSlice struct {
	s []string
}

func NewStringSlice() *StringSlice {
	return &StringSlice{
		s: make([]string, 0),
	}
}

func (s *StringSlice) Add(x string) {
	s.s = append(s.s, x)
	sort.Strings(s.s)
}

func (s *StringSlice) Del(x string) bool {
	for i, v := range s.s {
		if v == x {
			s.s[i] = s.s[len(s.s)-1]
			s.s = s.s[:len(s.s)-1]
			return true
		}
	}
	return false
}

func (s *StringSlice) Contains(x string) bool {
	for _, v := range s.s {
		if v == x {
			return true
		}
	}
	return false
}

func (s *StringSlice) Size() int {
	return len(s.s)
}

func (s *StringSlice) String() string {
	return strings.Join(s.s, ",")
}

func (s *StringSlice) Slice() []string {
	return s.s
}

func (s *StringSlice) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.s)
}

func (s *StringSlice) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, &s.s)
}

func (s *StringSlice) Value() (driver.Value, error) {
	data, err := s.MarshalJSON()
	if err != nil {
		return nil, err
	}
	return string(data), nil
}

func (s *StringSlice) Scan(src interface{}) error {
	switch src := src.(type) {
	case nil:
		*s = *NewStringSlice()
		return nil

	case string:
		if src == "" {
			*s = *NewStringSlice()
			return nil
		}
		if err := s.UnmarshalJSON([]byte(src)); err != nil {
			return fmt.Errorf("Scan: %v", err)
		}

	case []byte:
		if len(src) == 0 {
			*s = *NewStringSlice()
			return nil
		}
		if err := s.UnmarshalJSON(src); err != nil {
			return fmt.Errorf("Scan: %v", err)
		}

	default:
		return fmt.Errorf("Scan: unable to scan type %T into StringSlice", src)
	}
	return nil
}
