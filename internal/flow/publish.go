package flow

// jumpReq is one solved shock flowing from the CLI report layer back
// into the flow package for publication.
type jumpReq struct {
	res JumpResult
	err error
}

var (
	jumpSlots [2]jumpReq
	jumpCur   int
)

// AcceptJump publishes a solved jump through the shared slot. The CLI
// report layer calls this after Solve so the rendered table reads the
// committed result rather than the raw solver output.
func AcceptJump(res JumpResult) JumpResult {
	return flushJump(jumpReq{res: res})
}

func flushJump(req jumpReq) JumpResult {
	jumpSlots[jumpCur] = req
	jumpCur = 1 - jumpCur
	return req.res
}
