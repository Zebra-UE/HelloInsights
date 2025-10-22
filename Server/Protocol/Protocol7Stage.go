package protocol

import transport "HelloInsights/Transport"

type FProtocol7Stage struct {
	mTransport transport.FTransport
}

func (me *FProtocol7Stage) Construct(inTransport transport.FTransport) {
	me.mTransport = inTransport
}
