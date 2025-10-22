package stage

import (
	"io"
	"os"
)

type FStreamReader struct {
	file      *os.File
	buffer    []byte
	cursor    int64
	size      int64
	file_size int64
}

func (me *FStreamReader) Read(num int64) []byte {
	if me.cursor+num > me.size {
		me.fill(num)
	}
	chunk := me.buffer[me.cursor : me.cursor+num]
	return chunk
}

func Min(a int64, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func Max(a int64, b int64) int64 {
	if a < b {
		return b
	}
	return a
}

func (me *FStreamReader) fill(hint int64) {
	file_cursor, _ := me.file.Seek(0, io.SeekCurrent)
	file_remining := me.file_size - file_cursor
	remaining := me.size - me.cursor

	if hint+me.cursor > me.size {
		need_size := Min(file_remining, Max(hint+me.cursor, 4<<20))

		new_buffer := make([]byte, need_size)
		if me.buffer != nil {
			copy(new_buffer, me.buffer[me.cursor:])
		}
		me.buffer = new_buffer
		me.cursor = 0
		me.size = need_size

	} else if file_remining < me.cursor {
		new_buffer := make([]byte, remaining+hint)
		if me.buffer != nil {
			copy(new_buffer, me.buffer[me.cursor:])
		}
		me.buffer = new_buffer
		me.cursor = 0
		me.size = remaining + hint
	}

	n, err := me.file.Read(me.buffer[remaining:])
	if err != nil {

	}

	if n+int(remaining) > int(me.size) {

	}

}

func (me *FStreamReader) Advance(num int64) {
	me.cursor += num
}

func CreateStreamReader(file *os.File, space int64) *FStreamReader {
	var result = new(FStreamReader)
	result.file = file
	//result.buffer = make([]byte, space)
	result.cursor = 0
	result.size = 0
	fileInfo, _ := file.Stat()
	result.file_size = fileInfo.Size()
	return result
}
