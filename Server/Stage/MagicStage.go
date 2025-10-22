package stage

func isMatch(buffer []byte, target []byte) bool {
	result := true
	if len(buffer) != len(target) {
		return false
	}
	length := len(target)
	for i := 0; i < length; i++ {
		if target[i] != buffer[length-1-i] {
			result = false
			break
		}
	}

	return result
}

func MagicStage(reader *FStreamReader) int {

	target := []byte("ECRT")
	chunk := reader.Read(4)

	if isMatch(chunk, target) {
		return 1
	}
	target = []byte("2CRT")
	if isMatch(chunk, target) {
		return 2
	}

	target = []byte("TRCE")
	if isMatch(chunk, target) {
		reader.Advance(4)
		return 0
	}
	target = []byte("TRC2")
	if isMatch(chunk, target) {
		reader.Advance(4)
		return 0
	}
	if chunk[0] == 0 && chunk[1] == 0 && chunk[3] == 0 && chunk[4] == 1 {
		reader.Advance(4)
		return 0
	}
	return 1
}
