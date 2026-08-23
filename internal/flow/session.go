package flow

// lastState is the most recent dimensional station published by a
// session. publishState commits the station that was just computed.
var lastState FlowState

func publishState(s FlowState) FlowState {
	lastState = s
	return lastState
}
