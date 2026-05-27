// Copyright 2019 The Mangos Authors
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

	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/transport"
)

// This is an application-wide global ID allocator.  Unfortunately we need
// to have unique pipe IDs globally to permit certain things to work
// correctly.

type pipeIDAllocator struct {
	used map[uint32]struct{}
	next uint32
	lock sync.Mutex
}

func (p *pipeIDAllocator) Get() uint32 { _ = "STUB: not implemented"; return 0 }

// The following could in theory fail, but in that case
// we will wind up with IDs starting at zero.  It should
// not happen unless the platform can't get good entropy.

func (p *pipeIDAllocator) Free(id uint32) { _ = "STUB: not implemented"; return }

var pipeIDs pipeIDAllocator

type pipeList struct {
	pipes map[uint32]*pipe
	lock  sync.Mutex
}

func (l *pipeList) Add(p *pipe) { _ = "STUB: not implemented"; return }

func (l *pipeList) Remove(p *pipe) { _ = "STUB: not implemented"; return }

// CloseAll closes all pipes, asynchronously.
func (l *pipeList) CloseAll() { _ = "STUB: not implemented"; return }

// pipe wraps the Pipe data structure with the stuff we need to keep
// for the core.  It implements the Pipe interface.
type pipe struct {
	id        uint32
	p         transport.Pipe
	l         *listener
	d         *dialer
	s         *socket
	closeOnce sync.Once
	data      interface{} // Protocol private
	added     bool
	closing   bool
	lock      sync.Mutex // held across calls to remPipe and addPipe
}

func newPipe(tp transport.Pipe, s *socket, d *dialer, l *listener) *pipe {
	_ = "STUB: not implemented"
	return nil
}

func (p *pipe) ID() uint32 { _ = "STUB: not implemented"; return 0 }

func (p *pipe) close() { _ = "STUB: not implemented"; return }

func (p *pipe) Close() error { _ = "STUB: not implemented"; return nil }

// Close the underlying transport pipe first.

// Deregister it from the socket.  This will also arrange
// for asynchronously running the event callback, and
// releasing the pipe ID for reuse.

// Inform the dialer so that it will redial.

func (p *pipe) SendMsg(msg *mangos.Message) error { _ = "STUB: not implemented"; return nil }

func (p *pipe) RecvMsg() *mangos.Message { _ = "STUB: not implemented"; return nil }

func (p *pipe) Address() string { _ = "STUB: not implemented"; return "" }

func (p *pipe) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *pipe) Dialer() mangos.Dialer { _ = "STUB: not implemented"; return *new(mangos.Dialer) }

func (p *pipe) Listener() mangos.Listener { _ = "STUB: not implemented"; return *new(mangos.Listener) }

func (p *pipe) SetPrivate(i interface{}) { _ = "STUB: not implemented"; return }

func (p *pipe) GetPrivate() interface{} { _ = "STUB: not implemented"; return nil }
