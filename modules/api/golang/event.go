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

package api

import (
	"context"
	"errors"
	"sync"
)

// TODO: expand to support pub/sub behaviour?
// fan-in  : many-to-one
// fan-out : one-to-many
//         : many-to-many

type Function func(ctx context.Context, args ...interface{}) error

const (
	E_NULL uint32 = iota
	E_CONNECT
	E_DISCONNECT
	E_SLEEP
)

type Events struct {
	m   map[uint32]Function
	ctx context.Context
	sync.Mutex
}

func NewEvents(ctx context.Context) *Events {
	return &Events{
		m:   make(map[uint32]Function),
		ctx: ctx,
	}
}

func (e *Events) Handle(id uint32, fn Function) error {
	e.Lock()
	defer e.Unlock()
	if _, ok := e.m[id]; ok {
		return errors.New("duplicate event handler")
	}
	e.m[id] = fn
	return nil
}

func (e *Events) Signal(id uint32, args ...interface{}) error {
	e.Lock()
	fn, ok := e.m[id]
	e.Unlock()
	if !ok {
		return errors.New("event not handled")
	}
	return fn(e.ctx, args...)
}
