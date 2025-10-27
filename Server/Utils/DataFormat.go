package utils

func ToInt16(chunk []byte) int16 {
	result := int16(chunk[1])
	result = result << 8
	result += int16(chunk[0])
	return result
}

func ToUInt16(chunk []byte) uint16 {
	result := uint16(chunk[1])
	result = result << 8
	result += uint16(chunk[0])
	return result
}

func ToUint8(chunk []byte) uint8 {
	return uint8(chunk[0])
}
