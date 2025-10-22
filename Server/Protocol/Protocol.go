package protocol

import transport "HelloInsights/Transport"

type FProtocol interface {
	Construct(inTransport transport.FTransport)
}
