package main

import (
	stage "HelloInsights/Stage"
	"os"
)

// TSharedPtr<const IAnalysisSession> FAnalysisService::StartAnalysis(const TCHAR* SessionUri)
func main() {

	file, err := os.Open("E:/profile/成功进入局内.utrace")
	if err != nil {
		return
	}
	defer file.Close()

	reader := stage.CreateStreamReader(file, 4<<20)
	pipeline := stage.CreatePipeline(reader)
	pipeline.AddStage(stage.CreateMagicStage())
	for {
		pipeline.Execute()
		if pipeline.IsEmpty() {
			break
		}
	}

}
