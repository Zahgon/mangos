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

// Package perf provides utilities to measure mangos peformance against
// libnanomsg' perf tools.

package main

import (
	"os"
)

func usage() { _ = "STUB: not implemented"; return }

func doRemoteReqRepLatency(args []string) { _ = "STUB: not implemented"; return }

func doLocalReqRepLatency(args []string) { _ = "STUB: not implemented"; return }

func doRemoteLatency(args []string) { _ = "STUB: not implemented"; return }

func doLocalLatency(args []string) { _ = "STUB: not implemented"; return }

func doRemoteThroughput(args []string) { _ = "STUB: not implemented"; return }

func doLocalThroughput(args []string) { _ = "STUB: not implemented"; return }

func doInprocLat(args []string) { _ = "STUB: not implemented"; return }

func doInprocReqRepLatency(args []string) { _ = "STUB: not implemented"; return }

func doInprocThr(args []string) { _ = "STUB: not implemented"; return }

func main() {
	args := os.Args

	tries := 0
	for tries = 0; tries < 2; tries++ {
		switch args[0] {
		case "remote_reqlat":
			doRemoteReqRepLatency(args[1:])

		case "local_reqlat":
			doLocalReqRepLatency(args[1:])

		case "latency_client":
			fallthrough
		case "remote_lat":
			doRemoteLatency(args[1:])

		case "latency_server":
			fallthrough
		case "local_lat":
			doLocalLatency(args[1:])

		case "throughput_client":
			fallthrough
		case "remote_thr":
			doRemoteThroughput(args[1:])

		case "througput_server":
			fallthrough
		case "local_thr":
			doLocalThroughput(args[1:])

		case "inproc_thr":
			doInprocThr(args[1:])

		case "inproc_lat":
			doInprocLat(args[1:])

		case "inproc_reqlat":
			doInprocReqRepLatency(args[1:])

		default:
			args = args[1:]
		}
	}
	usage()
}
