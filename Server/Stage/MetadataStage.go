package stage

import (
	utils "HelloInsights/Utils"
)

func MetadataStage(reader *FStreamReader) int {
	chunk := reader.Read(2)

	MetadataSize := utils.ToInt16(chunk)

	reader.Advance(2 + int64(MetadataSize))

	return 0
}
