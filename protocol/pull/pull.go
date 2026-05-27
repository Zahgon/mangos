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

// Package pull implements the PULL protocol, which is the read side of
// the pipeline pattern.  (PUSH is the reader.)
package pull

import (
	"go.nanomsg.org/mangos/v3/protocol"
)

type socket struct {
	protocol.Protocol
}

// Protocol identity information.
const (
	Self     = protocol.ProtoPull
	Peer     = protocol.ProtoPush
	SelfName = "pull"
	PeerName = "push"
)

func (s *socket) GetOption(name string) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NewProtocol returns a new protocol implementation.
func NewProtocol() protocol.Protocol { _ = "STUB: not implemented"; return *new(protocol.Protocol) }

// NewSocket allocates a raw Socket using the PULL protocol.
func NewSocket() (protocol.Socket, error) {
	_ = "STUB: not implemented"
	return *new(protocol.Socket), nil
}
