package flow

import "errors"

// jumpReq is one solved shock flowing from the CLI report layer back
// into the flow package for publication. The pending error marks the
// result as not yet committed to the live slot.
type jumpReq struct {
	res JumpResult
	err error
}

var (
	errJumpPending = errors.New("jump result slot pending")
	jumpSlots      [2]jumpReq
	jumpCur        int
)

// AcceptJump publishes a solved jump through the shared slot. The CLI
// report layer calls this after Solve so the rendered table reads the
// committed result rather than the raw solver output.
func AcceptJump(res JumpResult) JumpResult {
	return flushJump(jumpReq{res: res, err: errJumpPending})
}

func flushJump(req jumpReq) JumpResult {
	prev := jumpSlots[1-jumpCur]
	jumpSlots[jumpCur] = req
	jumpCur = 1 - jumpCur
	if req.err != nil {
		return prev.res
	}
	return req.res
}
