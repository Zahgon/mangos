// Copyright 2020 The Mangos Authors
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

// Package tcp implements the TCP transport for mangos. To enable it simply
// import it.
package tcp

import (
	"net"
	"sync"

	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/transport"
)

const (
	// Transport is a transport.Transport for TCP.
	Transport = tcpTran(0)
)

func init() {
	transport.RegisterTransport(Transport)
}

type dialer struct {
	addr        string
	proto       transport.ProtocolInfo
	hs          transport.Handshaker
	maxRecvSize int
	d           net.Dialer
	lock        sync.Mutex
}

func (d *dialer) Dial() (_ transport.Pipe, err error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

func (d *dialer) SetOption(n string, v interface{}) error { _ = "STUB: not implemented"; return nil }

// The following options exist *only* for compatibility reasons.
// Remove them from new code.

// Enable (default time)

// Disable

func (d *dialer) GetOption(n string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type listener struct {
	addr        string
	bound       net.Addr
	proto       transport.ProtocolInfo
	l           net.Listener
	lc          net.ListenConfig
	maxRecvSize int
	handshaker  transport.Handshaker
	closeq      chan struct{}
	once        sync.Once
	lock        sync.Mutex
}

func (l *listener) Accept() (transport.Pipe, error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

func (l *listener) Listen() (err error) { _ = "STUB: not implemented"; return nil }

// We probably should be checking
// if this is a temporary error.
// If we run out of files we will
// spin hard here.

func (l *listener) Address() string { _ = "STUB: not implemented"; return "" }

func (l *listener) Close() error { _ = "STUB: not implemented"; return nil }

func (l *listener) SetOption(n string, v interface{}) error { _ = "STUB: not implemented"; return nil }

// The following options exist *only* for compatibility reasons.
// Remove them from new code.

// Enable (default time)

// Disable

func (l *listener) GetOption(n string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type tcpTran int

func (t tcpTran) Scheme() string { _ = "STUB: not implemented"; return "" }

func (t tcpTran) NewDialer(addr string, sock mangos.Socket) (transport.Dialer, error) {
	_ = "STUB: not implemented"
	return *new(transport.Dialer), nil
}

// check to ensure the provided addr resolves correctly.

func (t tcpTran) NewListener(addr string, sock mangos.Socket) (transport.Listener, error) {
	_ = "STUB: not implemented"
	return *new(transport.Listener), nil
}
