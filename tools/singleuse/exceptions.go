package main

// exceptionVo is a function or method that may stand although it is used in one place only.
type exceptionVo struct {
	// function is its folder, its type if it is a method, and its name, as the findings write them.
	function string
	reason   string
}

// agreedExceptions are those the owner agreed to for good; there is none yet. A new one needs the owner's word; one that
// is no longer needed fails the check. Those that only wait for their package to move are in baseline.go.
var agreedExceptions = []exceptionVo{}
