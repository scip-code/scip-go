package fieldowner

import "github.com/example/deplib"

var counter = deplib.CounterOpts{Name: "requests", Help: "Number of requests."}

var opts = deplib.Opts{Name: "requests"}

var pair = deplib.IntPair{Left: 1, Right: 2}
