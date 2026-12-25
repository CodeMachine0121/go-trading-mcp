package main

// backtestVo is a backtest that is submitted and then read as an assistant reads it.
type backtestVo struct {
	route   string
	body    string
	keepsAs string
	// expects is a text the answer must hold.
	expects string
	// between is run on the database before the answer is read, and note says so in the manifest.
	between string
	note    string
	// isLeftWaiting reads the answer at once instead of waiting for the end.
	isLeftWaiting bool
}

// Steps submit the backtest and keep the answer.
func (r backtestVo) Steps() []stepVo {
	steps := []stepVo{{user: "reader", method: "POST", route: r.route, body: r.body, remembersID: "run"}}
	if r.between != "" {
		steps = append(steps, stepVo{statements: r.between})
	}
	wait := "?waitSeconds=45"
	if r.isLeftWaiting {
		wait = ""
	}

	return append(steps, stepVo{
		user: "reader", method: "GET", route: "/backtest-runs/{run}" + wait,
		keepsAs: r.keepsAs, isAboutLastStep: true, expects: r.expects, note: r.note,
	})
}
