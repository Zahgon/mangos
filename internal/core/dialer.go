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

	"go.nanomsg.org/mangos/v3/transport"
)

type dialer struct {
	sync.Mutex
	d             transport.Dialer
	s             *socket
	addr          string
	closed        bool
	active        bool
	asynch        bool
	redialer      *time.Timer
	reconnTime    time.Duration
	reconnMinTime time.Duration
	reconnMaxTime time.Duration
	closeq        chan struct{}
}

func (d *dialer) Dial() error { _ = "STUB: not implemented"; return nil }

func (d *dialer) Close() error { _ = "STUB: not implemented"; return nil }

func (d *dialer) GetOption(n string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Pass it up to the socket

func (d *dialer) SetOption(n string, v interface{}) error { _ = "STUB: not implemented"; return nil }

// Transport specific options passed down.

func (d *dialer) Address() string {
	_ = "STUB: not implemented"

	// Socket calls this after the pipe is fully accepted (we got a good
	// SP layer connection) -- this way we still get the full backoff if
	// we achieve a TCP connect, but the upper layer protocols are mismatched,
	// or the remote peer just rejects us (such as if an already connected
	// pair pipe.)
	return ""
}

func (d *dialer) pipeConnected() { _ = "STUB: not implemented"; return }

func (d *dialer) pipeClosed() {
	_ = "STUB: not implemented"
	// We always want to sleep a little bit after the pipe closed down,
	// to avoid spinning hard.  This can happen if we connect, but the
	// peer refuses to accept our protocol.  Injecting at least a little
	// delay should help.
	return
}

func (d *dialer) dial(redial bool) error { _ = "STUB: not implemented"; return nil }

// We're no longer dialing, so let another reschedule happen, if
// appropriate.   This is quite possibly paranoia.  We should only
// be in this routine in the following circumstances:
//
// 1. Initial dialing (via Dial())
// 2. After a previously created pipe fails and is closed due to error.
// 3. After timing out from a failed connection attempt.

// Stop redialing, no further action.

// Exponential backoff, and jitter.  Our backoff grows at
// about 1.3x on average, so we don't penalize a failed
// connection too badly.

func (d *dialer) redial() { _ = "STUB: not implemented"; return }
