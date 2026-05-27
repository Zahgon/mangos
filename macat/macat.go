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

// Package macat implements a command-line interface to send and receive
// data via the mangos implementation of the SP (nanomsg) protocols.  It is
// designed to be suitable for use as a drop-in replacement for nanocat(1).`
package macat

import (
	"crypto/tls"
	"io"
	"time"

	"github.com/gdamore/optopia"

	"go.nanomsg.org/mangos/v3"
)

// Duration is our internal duration, which parses bare numbers as seconds.
// Otherwise it's just a time.Duration.
type Duration time.Duration

// UnmarshalText implements the encoding.TextUnmarshaller.  It parses
// bare integers as strings for legacy reasons.
func (d *Duration) UnmarshalText(b []byte) error { _ = "STUB: not implemented"; return nil }

// App is an instance of the macat application.
type App struct {
	verbose       int
	dialAddr      []string
	bindAddr      []string
	subscriptions []string
	recvTimeout   Duration
	sendTimeout   Duration
	sendInterval  Duration
	sendDelay     Duration
	sendData      []byte
	printFormat   string
	sock          mangos.Socket
	tlsCfg        tls.Config
	certFile      string
	keyFile       string
	noVerifyTLS   bool
	options       *optopia.Options
	count         int
	countSet      bool
	stdOut        io.Writer
}

func mustSucceed(e error) { _ = "STUB: not implemented"; return }

func (a *App) setSocket(f func() (mangos.Socket, error)) error {
	_ = "STUB: not implemented"
	return nil
}

func (a *App) addDial(addr string) error { _ = "STUB: not implemented"; return nil }

func (a *App) addBind(addr string) error { _ = "STUB: not implemented"; return nil }

func (a *App) addBindIPC(path string) error { _ = "STUB: not implemented"; return nil }

func (a *App) addDialIPC(path string) error { _ = "STUB: not implemented"; return nil }

func (a *App) addBindLocal(port string) error { _ = "STUB: not implemented"; return nil }

func (a *App) addDialLocal(port string) error { _ = "STUB: not implemented"; return nil }

func (a *App) addSub(sub string) error { _ = "STUB: not implemented"; return nil }

func (a *App) setSendData(data string) error { _ = "STUB: not implemented"; return nil }

func (a *App) setSendFile(path string) error { _ = "STUB: not implemented"; return nil }

func (a *App) setFormat(f string) error { _ = "STUB: not implemented"; return nil }

func (a *App) setCert(path string) error { _ = "STUB: not implemented"; return nil }

func (a *App) setKey(path string) error { _ = "STUB: not implemented"; return nil }

func (a *App) setCaCert(path string) error { _ = "STUB: not implemented"; return nil }

func (a *App) getOptions() []*optopia.Option { _ = "STUB: not implemented"; return nil }

// Initialize initializes an instance of the app.
func (a *App) Initialize() { _ = "STUB: not implemented"; return }

/*
The macat command is a command-line interface to send and receive
data via the mangos implementation of the SP (nanomsg) protocols.  It is
designed to be suitable for use as a drop-in replacement for nanocat(1).`

Summary = "command line interface to the mangos messaging library"
*/

// Help returns a help string.
func (a *App) Help() string { _ = "STUB: not implemented"; return "" }

func (a *App) printMsg(msg *mangos.Message) { _ = "STUB: not implemented"; return }

func (a *App) recvLoop() error { _ = "STUB: not implemented"; return nil }

// Survey completion

func (a *App) sendLoop() error { _ = "STUB: not implemented"; return nil }

func (a *App) sendRecvLoop() error { _ = "STUB: not implemented"; return nil }

// maximum wait time is upper bound of recvTimeout and
// sendInterval

func (a *App) replyLoop() error { _ = "STUB: not implemented"; return nil }

func (a *App) cleanup() { _ = "STUB: not implemented"; return }

// for draining

// Run runs the instance of the application.
func (a *App) Run(args ...string) error { _ = "STUB: not implemented"; return nil }

// TLS addresses require a certificate to be supplied.

// XXX: ugly hack - work around TCP slow start

// Start main processing
