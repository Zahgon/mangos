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

// Package inproc implements an simple inproc transport for mangos.
// To enable it simply import it.
package inproc

import (
	"sync"

	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/transport"
)

// Transport is a transport.Transport for intra-process communication.
const Transport = inprocTran(0)

// inproc implements the Pipe interface on top of channels.
type inproc struct {
	rq        chan *transport.Message
	wq        chan *transport.Message
	closeq    chan struct{}
	readyq    chan struct{}
	selfProto uint16
	peerProto uint16
	addr      addr
	peer      *inproc
	once      sync.Once
}

type addr string

func (a addr) String() string { _ = "STUB: not implemented"; return "" }

func (addr) Network() string { _ = "STUB: not implemented"; return "" }

type listener struct {
	addr      string
	selfProto uint16
	peerProto uint16
	active    bool
	closed    bool
	accepters []*inproc
}

type inprocTran int

var listeners struct {
	// Who is listening, on which "address"?
	byAddr map[string]*listener
	cv     sync.Cond
	mx     sync.Mutex
}

func init() {
	listeners.byAddr = make(map[string]*listener)
	listeners.cv.L = &listeners.mx

	transport.RegisterTransport(Transport)
}

func (p *inproc) Recv() (*transport.Message, error) { _ = "STUB: not implemented"; return nil, nil }

func (p *inproc) Send(m *mangos.Message) error {
	_ = "STUB: not implemented"

	// Upper protocols expect to have to pick header and body part.
	// Also we need to have a fresh copy of the message for receiver, to
	// break ownership.
	return nil
}

func (p *inproc) Close() error { _ = "STUB: not implemented"; return nil }

func (p *inproc) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// We have no special properties

type dialer struct {
	addr      string
	selfProto uint16
	peerProto uint16
}

func (d *dialer) Dial() (transport.Pipe, error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

// NB: No timeouts here!

func (*dialer) SetOption(string, interface{}) error { _ = "STUB: not implemented"; return nil }

func (*dialer) GetOption(string) (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

func (l *listener) Listen() error { _ = "STUB: not implemented"; return nil }

func (l *listener) Address() string { _ = "STUB: not implemented"; return "" }

func (l *listener) Accept() (mangos.TranPipe, error) {
	_ = "STUB: not implemented"
	return *new(mangos.TranPipe), nil
}

func (*listener) SetOption(string, interface{}) error { _ = "STUB: not implemented"; return nil }

func (*listener) GetOption(string) (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

func (l *listener) Close() error { _ = "STUB: not implemented"; return nil }

func (inprocTran) Scheme() string { _ = "STUB: not implemented"; return "" }

func (t inprocTran) NewDialer(addr string, sock mangos.Socket) (transport.Dialer, error) {
	_ = "STUB: not implemented"
	return *new(transport.Dialer), nil
}

func (t inprocTran) NewListener(addr string, sock mangos.Socket) (transport.Listener, error) {
	_ = "STUB: not implemented"
	return *new(transport.Listener), nil
}
