package stage

import utils "HelloInsights/Utils"

type Pipeline struct {
	reader     *FStreamReader
	processers []IProcesser
	index      int
}

func (me *Pipeline) AddStage(processer IProcesser) {
	me.processers = append(me.processers, processer)
}

func (me *Pipeline) IsEmpty() bool {
	return len(me.processers) == 0
}

func (me *Pipeline) Transition() {
	if me.index >= 0 && me.index < len(me.processers) {

	}
	me.index += 1
	if me.index >= 0 && me.index < len(me.processers) {

	}

}

func (me *Pipeline) Execute() {
	processer := me.processers[me.index]
	errno, err := processer.OnData(me)
	if err != nil {
		return
	}
	if errno != 0 {

	}
}

func (me *Pipeline) Advance(num int64) {
	me.reader.Advance(num)
}

func (me *Pipeline) Read(num int64) []byte {
	return me.reader.Read(num)
}

func (me *Pipeline) ReadInt16() int16 {
	chunk := me.Read(2)
	return utils.ToInt16(chunk)
}
func (me *Pipeline) ReadInt8() int8 {
	chunk := me.Read(1)
	return int8(chunk[0])
}

func (me *Pipeline) ReadUInt8() uint8 {
	chunk := me.Read(1)
	return uint8(chunk[0])
}

func CreatePipeline(reader *FStreamReader) *Pipeline {
	result := new(Pipeline)
	result.reader = reader

	return result
}
