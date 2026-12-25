package main

// exceptionVo is a function or method that may stand although it is used in one place only.
type exceptionVo struct {
	// function is its folder, its type if it is a method, and its name, as the findings write them.
	function string
	reason   string
}

// agreedExceptions are those the owner agreed to. A new one needs the owner's word; one that is no longer needed fails
// the check.
var agreedExceptions = []exceptionVo{
	{
		function: "cmd/server.registerFeatures",
		reason:   "the one list of the features; the tests register them through it, with the trading service mocked",
	},
}
