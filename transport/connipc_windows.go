//go:build windows
// +build windows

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

package transport

func (p *connipc) Send(msg *Message) error { _ = "STUB: not implemented"; return nil }

// On Windows, we have to put everything into a contiguous buffer.
// This is to workaround bugs in legacy libnanomsg.  Eventually we
// might do away with this logic, but only when legacy libnanomsg
// has been fixed.  This puts some pressure on the gc too, which
// makes me pretty sad.

// send length header

func (p *connipc) Recv() (*Message, error) { _ = "STUB: not implemented"; return nil, nil }

// Limit messages to the maximum receive value, if not
// unlimited.  This avoids a potential denial of service.
