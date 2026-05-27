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

// pubsub implements a publish/subscribe example.  server is a listening
// pub socket, and clients are dialing sub sockets.
//
// To use:
//
//	$ go build .
//	$ url=tcp://127.0.0.1:40899
//	$ ./pubsub server $url server & server=$! && sleep 1
//	$ ./pubsub client $url client0 & client0=$!
//	$ ./pubsub client $url client1 & client1=$!
//	$ ./pubsub client $url client2 & client2=$!
//	$ sleep 5
//	$ kill $server $client0 $client1 $client2
package main

import (
	"fmt"
	"os"

	// register transports
	_ "go.nanomsg.org/mangos/v3/transport/all"
)

func die(format string, v ...interface{}) { _ = "STUB: not implemented"; return }

func date() string { _ = "STUB: not implemented"; return "" }

func server(url string) { _ = "STUB: not implemented"; return }

// Could also use sock.RecvMsg to get header

func client(url string, name string) { _ = "STUB: not implemented"; return }

// Empty byte array effectively subscribes to everything

func main() {
	if len(os.Args) > 2 && os.Args[1] == "server" {
		server(os.Args[2])
		os.Exit(0)
	}
	if len(os.Args) > 3 && os.Args[1] == "client" {
		client(os.Args[2], os.Args[3])
		os.Exit(0)
	}
	fmt.Fprintf(os.Stderr, "Usage: pubsub server|client <URL> <ARG>\n")
	os.Exit(1)
}
