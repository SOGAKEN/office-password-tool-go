package reporter

import "time"

// Result は処理結果
type Result struct {
	FilePath     string    `json:"filePath"`
	Status       string    `json:"status"`
	ErrorMessage string    `json:"errorMessage,omitempty"`
	ProcessedAt  time.Time `json:"processedAt"`
}

// Statistics は統計情報
type Statistics struct {
	Total    int           `json:"total"`
	Success  int           `json:"success"`
	Skipped  int           `json:"skipped"`
	Failed   int           `json:"failed"`
	Locked   int           `json:"locked"`
	Duration time.Duration `json:"duration,omitempty"`
}

// calculateStats は結果から統計を計算
func calculateStats(results []Result) Statistics {
	stats := Statistics{}

	for _, result := range results {
		switch result.Status {
		case "Success":
			stats.Success++
		case "Skipped":
			stats.Skipped++
		case "Failed", "AccessDenied":
			stats.Failed++
		case "Locked":
			stats.Locked++
		}
	}

	stats.Total = len(results)
	return stats
}
