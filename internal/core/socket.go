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
	"time"

	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/transport"
)

// Message is just a local alias for mangos.Message
type Message = mangos.Message

// defaultMaxRxSize is the default maximum Rx size
const defaultMaxRxSize = 1024 * 1024

const defaultReconnMinTime = time.Millisecond * 100

const defaultReconnMaxTime = time.Duration(0)

// socket is the meaty part of the core information.
type socket struct {
	proto mangos.ProtocolBase

	sync.Mutex

	closed        bool          // true if Socket was closed at API level
	reconnMinTime time.Duration // reconnect time after error or disconnect
	reconnMaxTime time.Duration // max reconnect interval
	maxRxSize     int           // max recv size
	dialAsynch    bool          // asynchronous dialing?

	listeners []*listener
	dialers   []*dialer
	pipes     pipeList
	pipehook  mangos.PipeEventHook
}

type context struct {
	mangos.ProtocolContext
}

func (s *socket) addPipe(tp transport.Pipe, d *dialer, l *listener) {
	_ = "STUB: not implemented"
	return
}

// Add to the list of pipes for the socket; this also reserves an ID
// for it.

// This call resets the redial time in the dialer.  Its
// kind of ugly that we have the socket doing this, but
// the scope is narrow, and it works.

func (s *socket) remPipe(p *pipe) { _ = "STUB: not implemented"; return }

// Don't free the pipe ID until the callback is run, to
// ensure no use-after-free of the ID itself.

func newSocket(proto mangos.ProtocolBase) *socket { _ = "STUB: not implemented"; return nil }

// MakeSocket is intended for use by Protocol implementations.  The intention
// is that they can wrap this to provide a "proto.NewSocket()" implementation.
func MakeSocket(proto mangos.ProtocolBase) mangos.Socket {
	_ = "STUB: not implemented"
	return *new(mangos.Socket)
}

func (s *socket) Close() error { _ = "STUB: not implemented"; return nil }

// ensure we don't add new listeners or dialers

func (ctx context) Send(b []byte) error { _ = "STUB: not implemented"; return nil }

func (ctx context) Recv() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (s *socket) OpenContext() (mangos.Context, error) {
	_ = "STUB: not implemented"
	return *new(mangos.Context), nil
}

func (s *socket) SendMsg(msg *Message) error { _ = "STUB: not implemented"; return nil }

func (s *socket) Send(b []byte) error { _ = "STUB: not implemented"; return nil }

func (s *socket) RecvMsg() (*Message, error) { _ = "STUB: not implemented"; return nil, nil }

func (s *socket) Recv() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (s *socket) getTransport(addr string) transport.Transport {
	_ = "STUB: not implemented"
	return *new(transport.Transport)
}

func (s *socket) DialOptions(addr string, opts map[string]interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *socket) Dial(addr string) error { _ = "STUB: not implemented"; return nil }

func (s *socket) NewDialer(addr string, options map[string]interface{}) (mangos.Dialer, error) {
	_ = "STUB: not implemented"
	return *new(mangos.Dialer), nil
}

func (s *socket) ListenOptions(addr string, options map[string]interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *socket) Listen(addr string) error { _ = "STUB: not implemented"; return nil }

func (s *socket) NewListener(addr string, options map[string]interface{}) (mangos.Listener, error) {
	_ = "STUB: not implemented"
	// This function sets up a goroutine to accept inbound connections.
	// The accepted connection will be added to a list of accepted
	// connections.  The Listener just needs to listen continuously,
	// as we assume that we want to continue to receive inbound
	// connections without limit.
	return *new(mangos.Listener), nil
}

func (s *socket) SetOption(name string, value interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *socket) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *socket) Info() mangos.ProtocolInfo {
	_ = "STUB: not implemented"
	return *new(mangos.ProtocolInfo)
}

func (s *socket) SetPipeEventHook(newhook mangos.PipeEventHook) mangos.PipeEventHook {
	_ = "STUB: not implemented"
	return *new(mangos.PipeEventHook)
}
