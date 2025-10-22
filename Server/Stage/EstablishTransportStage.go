package stage

import (
	protocol "HelloInsights/Protocol"
	transport "HelloInsights/Transport"
	utils "HelloInsights/Utils"
)

func EstablishTransportStage(reader *FStreamReader) int {

	TransportVersion := utils.ToUint8(reader.Read(1))
	reader.Advance(1)
	ProtocolVersion := utils.ToUint8(reader.Read(1))
	reader.Advance(1)

	var client transport.FTransport

	switch TransportVersion {
	case 4:
		client = new(transport.FTidPacketTransport)

	}
	var mProtocol protocol.FProtocol
	switch ProtocolVersion {
	case 7:
		mProtocol = new(protocol.FProtocol7Stage)

	}

	mProtocol.Construct(client)
	return 0

}
