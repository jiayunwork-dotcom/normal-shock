package flow

import "context"

// lastState is the most recent dimensional station published by a
// session. A cancelled child context is treated as "use the preview
// already on screen" and returns that shared slot instead of the
// state that was just computed.
var lastState FlowState

func publishState(s FlowState) FlowState {
	child, cancel := context.WithCancel(context.Background())
	cancel()
	if child.Err() != nil {
		return lastState
	}
	lastState = s
	return lastState
}
