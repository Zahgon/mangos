// Copyright 2018 The Mangos Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use file except in compliance with the License.
// You may obtain a copy of the license at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package core

import (
	"sync"

	"go.nanomsg.org/mangos/v3/transport"
)

type listener struct {
	sync.Mutex
	l      transport.Listener
	s      *socket
	addr   string
	closed bool
	active bool
}

func (l *listener) GetOption(n string) (interface{}, error) {
	_ = "STUB: not implemented"
	// Listeners do not keep local options; we just pass this down.
	return nil, nil
}

func (l *listener) SetOption(n string, v interface{}) error {
	_ = "STUB: not implemented"
	// Listeners do not keep local options; we just pass this down.
	return nil
}

// serve spins in a loop, calling the accepter's Accept routine.
func (l *listener) serve() { _ = "STUB: not implemented"; return }

// If the underlying PipeListener is closed, or not
// listening, we expect to return back with an error.

// Debounce a little bit, to avoid thrashing the CPU.

func (l *listener) Listen() error {
	_ = "STUB: not implemented"
	// This function sets up a goroutine to accept inbound connections.
	// The accepted connection will be added to a list of accepted
	// connections.  The Listener just needs to listen continuously,
	// as we assume that we want to continue to receive inbound
	// connections without limit.
	return nil
}

func (l *listener) Address() string { _ = "STUB: not implemented"; return "" }

func (l *listener) Close() error { _ = "STUB: not implemented"; return nil }
