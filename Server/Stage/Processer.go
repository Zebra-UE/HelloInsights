package stage

import (
	utils "HelloInsights/Utils"
	"errors"
)

type IProcesser interface {
	OnData(*Pipeline) (int64, error)
}

type ITransport interface {
	update(*Pipeline) int
}

type FMagicStage struct {
}

func isMatch(left []byte, right []byte) bool {
	if len(left) != len(right) {
		return false
	}
	result := true
	for i := 0; i < len(right); i++ {
		j := len(left) - i - 1
		if left[j] != right[i] {
			result = false
			break
		}
	}
	return result
}

func (me *FMagicStage) OnData(pipeline *Pipeline) (int64, error) {

	chunk := pipeline.Read(4)
	if isMatch(chunk, []byte("ECRT")) {
		return 0, errors.New("Big endian traces are currently not supported.")
	}
	if isMatch(chunk, []byte("2CRT")) {
		return 0, errors.New("Big endian traces are currently not supported.")
	}
	if isMatch(chunk, []byte("TRCE")) {
		pipeline.AddStage(CreateEstablishTransportStage())
		pipeline.Transition()
		pipeline.Advance(4)
		return 0, nil
	}
	if isMatch(chunk, []byte("TRC2")) {
		pipeline.AddStage(CreateMetadataStage())
		pipeline.Transition()
		pipeline.Advance(4)
		return 0, nil
	}

	return 0, errors.New("The file or stream was not recognized as trace stream.")

}

func CreateMagicStage() IProcesser {
	result := FMagicStage{}
	return &result
}

type FMetadataStage struct {
}

func (me *FMetadataStage) OnData(pipeline *Pipeline) (int64, error) {

	MetadataSize := pipeline.ReadInt16()

	pipeline.AddStage(CreateEstablishTransportStage())
	pipeline.Transition()
	pipeline.Advance(int64(MetadataSize) + 2)
	return 0, nil
}

func CreateMetadataStage() *FMetadataStage {
	result := new(FMetadataStage)
	return result
}

type FEstablishTransportStage struct {
}

func (me *FEstablishTransportStage) OnData(pipeline *Pipeline) (int64, error) {

	TransportVersion := pipeline.ReadUInt8()
	pipeline.Advance(1)
	ProtocolVersion := pipeline.ReadUInt8()
	pipeline.Advance(1)
	var transport ITransport

	switch TransportVersion {
	case 4:
		transport = CreateTidPacketTransportSync()
	}
	switch ProtocolVersion {
	case 7:
		pipeline.AddStage(CreateProtocol7Stage(transport))
		pipeline.Transition()
	}

	return 0, nil
}

func CreateEstablishTransportStage() *FEstablishTransportStage {
	result := new(FEstablishTransportStage)

	return result
}



type FProtocol7Stage struct {
	transport ITransport
}

const (
	Ok    = 0
	Error = 1
)

func (me *FProtocol7Stage) OnData(pipeline *Pipeline) (int64, error) {

	Result := me.transport.update(pipeline)
	if Result == Error {
		return 0, nil
	}
	return 0, nil
}

func CreateProtocol7Stage(transport ITransport) *FProtocol7Stage {
	result := new(FProtocol7Stage)
	result.transport = transport
	return result
}

type FThreadStream struct {
	buffer []byte
	ThreadId uint32
}

type FTidPacketTransportSync struct {
	threads []FThreadStream
}


func CreateTidPacketTransportSync() *FTidPacketTransportSync {
	result := new(FTidPacketTransportSync)

	return result
}

const (
	EncodedMarker = 0x8000
	PartialMarker = 0x4000
	ThreadIdMask  = PartialMarker - 1
)

const (
	NeedMoreData = 0
	Continue     = 1
	ReadError    = 2
)

func (me *FTidPacketTransportSync) update(pipeline *Pipeline) int {

	for {
		result := me.readPacket(pipeline)
		if result != Continue {
			break
		}
	}
	return 0
}



type FTidPacketBase struct {
	PacketSize uint16
	ThreadId   uint16
}

func (me *FTidPacketBase) read(pipeline *Pipeline) {
	chunk := pipeline.Read(4)
	me.PacketSize = utils.ToUInt16(chunk[0:2])
	me.ThreadId = utils.ToUInt16(chunk[2:])
}

func (me *FTidPacketTransportSync) FindOrAddThread(ThreadId int ,bAddIfNotFound bool) *FTidPacketBase{
	
	for _,thread : me.threads.enteries {
		if thread.ThreadId == ThreadId {
			return thread
		}
	}

	if !bAddIfNotFound {
		return nil
	}
	var Thread FThreadStream
	Thread.ThreadId = ThreadId
	
	append(me.threads,&Thread)
	


	return nil
}

func (me *FTidPacketTransportSync) readPacket(pipeline *Pipeline) int {

	PacketBase := new(FTidPacketBase)
	PacketBase.read(pipeline)

	pipeline.Advance(int64(PacketBase.PacketSize))

	ThreadId := PacketBase.ThreadId & ThreadIdMask
	if ThreadId == 0x3fff {
		return NeedMoreData
	}
	bIsPartial := (ThreadId & PartialMarker) > 0
	Thread := me.FindOrAddThread(ThreadId, !bIsPartial)
	if Thread == nil {
		return Continue
	}
	DataSize := PacketBase.PacketSize - 4 // sizeof(FTidPacketBase)

	if (PacketBase.ThreadId & EncodedMarker) > 0 {
		DecodedSize := 
	} else {

		copy(Thread.buffer, chunk, DataSize)
	}

	return Continue
}
