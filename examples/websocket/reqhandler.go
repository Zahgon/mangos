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

package main

import (
	"net/http"

	"go.nanomsg.org/mangos/v3"
	// register ws transport
)

// reqHandler just spins on the socket and reads messages.  It replies
// with "REPLY <time>".  Not very interesting...

func reqHandler(sock mangos.Socket) {
	_ = "STUB: not implemented"

	// don't care about the content of received message
	return
}

func addReqHandler(mux *http.ServeMux, port int) { _ = "STUB: not implemented"; return }
