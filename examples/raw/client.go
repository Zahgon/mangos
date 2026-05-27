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
	"sync"

	// register transports
	_ "go.nanomsg.org/mangos/v3/transport/all"
)

// synchronize our output messaging so we don't overlap
var lock sync.Mutex

func clientWorker(url string, id int) { _ = "STUB: not implemented"; return }

// Leave this in Cooked mode!

// send an empty messsage

func client(url string, nworkers int) { _ = "STUB: not implemented"; return }
