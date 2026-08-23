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
	checkSlots[checkCur] = req
	checkCur = 1 - checkCur
	return req.rep
}
