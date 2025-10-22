package main

import (
	stage "HelloInsights/Stage"
)

// TSharedPtr<const IAnalysisSession> FAnalysisService::StartAnalysis(const TCHAR* SessionUri)
func main() {

	if err != nil {
		return
	}
	defer file.Close()

	var Buffer = stage.CreateStreamReader(file, 4<<20)

	result := stage.MagicStage(Buffer)
	if result > 0 {
		return
	}

	result = stage.MetadataStage(Buffer)

	if result > 0 {
		return
	}

	result = stage.EstablishTransportStage(Buffer)

	if result > 0 {
		return
	}

}
