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

// Package tlstcp implements the TLS over TCP transport for mangos.
// To enable it simply import it.
package tlstcp

import (
	"crypto/tls"
	"net"
	"sync"

	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/transport"
)

// Transport is a transport.Transport for TLS over TCP.
const Transport = tlsTran(0)

func init() {
	transport.RegisterTransport(Transport)
}

type dialer struct {
	addr        string
	proto       transport.ProtocolInfo
	hs          transport.Handshaker
	d           *net.Dialer
	config      *tls.Config
	maxRecvSize int
	lock        sync.Mutex
}

func (d *dialer) Dial() (transport.Pipe, error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

func (d *dialer) SetOption(n string, v interface{}) error { _ = "STUB: not implemented"; return nil }

// The following options exist *only* for compatibility reasons.
// Remove them from new code.

// We don't support disabling Nagle anymore.

// Enable (default time)

// Disable

func (d *dialer) GetOption(n string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Compatibility only, always true

type listener struct {
	addr        string
	bound       net.Addr
	lc          net.ListenConfig
	l           net.Listener
	maxRecvSize int
	proto       transport.ProtocolInfo
	config      *tls.Config
	hs          transport.Handshaker
	closeQ      chan struct{}
	once        sync.Once
	lock        sync.Mutex
}

func (l *listener) Listen() error { _ = "STUB: not implemented"; return nil }

func (l *listener) Address() string { _ = "STUB: not implemented"; return "" }

func (l *listener) Accept() (transport.Pipe, error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

func (l *listener) Close() error { _ = "STUB: not implemented"; return nil }

func (l *listener) SetOption(n string, v interface{}) error { _ = "STUB: not implemented"; return nil }

// Legacy stuff follows

func (l *listener) GetOption(n string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type tlsTran int

func (t tlsTran) Scheme() string { _ = "STUB: not implemented"; return "" }

func (t tlsTran) NewDialer(addr string, sock mangos.Socket) (transport.Dialer, error) {
	_ = "STUB: not implemented"
	return *new(transport.Dialer), nil
}

// check to ensure the provided addr resolves correctly.

// NewListener implements the Transport NewListener method.
func (t tlsTran) NewListener(addr string, sock mangos.Socket) (transport.Listener, error) {
	_ = "STUB: not implemented"
	return *new(transport.Listener), nil
}
