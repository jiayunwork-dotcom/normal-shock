package cli

import (
	"errors"

	"normal-shock/internal/flow"
)

// checkReq carries one cross-rule report through the checks pipeline.
// A pending error means the report has not been committed to the live
// slot yet.
type checkReq struct {
	rep flow.CheckReport
	err error
}

var (
	errCheckPending = errors.New("check report slot pending")
	checkSlots      [2]checkReq
	checkCur        int
)

func flushCheckReport(rep flow.CheckReport) flow.CheckReport {
	req := checkReq{rep: rep, err: errCheckPending}
	prev := checkSlots[1-checkCur]
	checkSlots[checkCur] = req
	checkCur = 1 - checkCur
	if req.err != nil {
		if len(prev.rep.Rules) == 0 {
			out := rep
			for i := range out.Rules {
				out.Rules[i].Passed = false
			}
			return out
		}
		return prev.rep
	}
	return req.rep
}
