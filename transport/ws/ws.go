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

// Package ws implements a simple WebSocket transport for mangos.
// To enable it simply import it.
package ws

import (
	"net"
	"net/http"
	"net/url"
	"sync"

	"github.com/gorilla/websocket"

	"go.nanomsg.org/mangos/v3"
	"go.nanomsg.org/mangos/v3/transport"
)

// Some special options
const (
	// OptionWebSocketMux is a retrieve-only property used to obtain
	// the *http.ServeMux instance associated with the server.  This
	// can be used to subsequently register additional handlers for
	// different URIs.  This option is only valid on a Listener.
	// Generally you use this option when you want to use the standard
	// mangos Listen() method to start up the server.
	OptionWebSocketMux = "WEBSOCKET-MUX"

	// OptionWebSocketHandler is used to obtain the underlying
	// http.Handler (websocket.Server) object, so you can use this
	// on your own http.Server instances.  It is a gross error to use
	// the value returned by this method on an http server if the
	// server is also started with mangos Listen().  This means that you
	// will use at most either this option, or OptionWebSocketMux, but
	// never both.  This option is only valid on a listener.
	OptionWebSocketHandler = "WEBSOCKET-HANDLER"

	// OptionWebSocketCheckOrigin controls the check of the origin of the
	// underlying Listener (websocket.Upgrader).
	// Excerpt from https://godoc.org/github.com/gorilla/websocket:
	// Web browsers allow Javascript applications to open a WebSocket
	// connection to any host. It's up to the server to enforce an origin
	// policy using the Origin request header sent by the browser. The
	// Upgrader calls the function specified in the CheckOrigin field to
	// check the origin. If the CheckOrigin function returns false, then
	// the Upgrade method fails the WebSocket handshake with HTTP status
	// 403. If the CheckOrigin field is nil, then the Upgrader uses a safe
	// default: fail the handshake if the Origin request header is present
	// and not equal to the Host request header. An application can allow
	// connections from any origin by specifying a function that always
	// returns true:
	//
	// var upgrader = websocket.Upgrader{
	//         CheckOrigin: func(r *http.Request) bool { return true },
	// }
	//
	// The deprecated Upgrade function does not enforce an origin policy.
	// It's the application's responsibility to check the Origin header
	// before calling Upgrade.
	OptionWebSocketCheckOrigin = "WEBSOCKET-CHECKORIGIN"

	// Transport is a transport.Transport for WebSocket
	Transport = wsTran(0)
)

type options map[string]interface{}

func init() {
	transport.RegisterTransport(Transport)
}

// GetOption retrieves an option value.
func (o options) get(name string) (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

// SetOption sets an option.  We have none, so just ErrBadOption.
func (o options) set(name string, val interface{}) error { _ = "STUB: not implemented"; return nil }

// wsPipe implements the Pipe interface on a websocket
type wsPipe struct {
	ws      *websocket.Conn
	proto   transport.ProtocolInfo
	addr    string
	open    bool
	wg      sync.WaitGroup
	options map[string]interface{}
	iswss   bool
	dtype   int
	sync.Mutex
}

type wsTran int

func (w *wsPipe) Recv() (*mangos.Message, error) {
	_ = "STUB: not implemented"

	// We ignore the message type for receive.
	return nil, nil
}

func (w *wsPipe) Send(m *mangos.Message) error { _ = "STUB: not implemented"; return nil }

func (w *wsPipe) Close() error { _ = "STUB: not implemented"; return nil }

func (w *wsPipe) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type dialer struct {
	addr  string // url
	proto mangos.ProtocolInfo
	opts  options
	iswss bool
}

func (d *dialer) Dial() (transport.Pipe, error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

func (d *dialer) SetOption(n string, v interface{}) error { _ = "STUB: not implemented"; return nil }

func (d *dialer) GetOption(n string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type listener struct {
	pending  []*wsPipe
	lock     sync.Mutex
	cv       sync.Cond
	running  bool
	noserve  bool
	addr     string
	bound    *net.TCPAddr
	anon     bool // anonymous port selected
	closed   bool
	ug       websocket.Upgrader
	htsvr    *http.Server
	mux      *http.ServeMux
	url      *url.URL
	listener net.Listener
	proto    transport.ProtocolInfo
	opts     options
	iswss    bool
}

func (l *listener) SetOption(n string, v interface{}) error { _ = "STUB: not implemented"; return nil }

func (l *listener) GetOption(n string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Caller intends to use use in his own server, so mark
// us running.  If he didn't mean this, the side effect is
// that Accept() will appear to hang, even though Listen()
// is not called yet.

func (l *listener) Listen() error { _ = "STUB: not implemented"; return nil }

// The HTTP framework is going to call us, so we use that rather than
// listening on our own.  We just fake this out.

// We listen separately, that way we can catch and deal with the
// case of a port already in use.  This also lets us configure
// properties of the underlying TCP connection.

func (l *listener) Accept() (transport.Pipe, error) {
	_ = "STUB: not implemented"
	return *new(transport.Pipe), nil
}

func (l *listener) handler(ws *websocket.Conn, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

// We must not return before the socket is closed, because
// our caller will close the websocket on our return.

func (l *listener) Close() error { _ = "STUB: not implemented"; return nil }

func (l *listener) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (l *listener) Address() string { _ = "STUB: not implemented"; return "" }

func (wsTran) Scheme() string { _ = "STUB: not implemented"; return "" }

func (wsTran) NewDialer(addr string, sock mangos.Socket) (transport.Dialer, error) {
	_ = "STUB: not implemented"
	return *new(transport.Dialer), nil
}

func (t wsTran) NewListener(addr string, sock mangos.Socket) (transport.Listener, error) {
	_ = "STUB: not implemented"
	return *new(transport.Listener), nil
}

func (wsTran) listener(addr string, sock mangos.Socket) (*listener, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
