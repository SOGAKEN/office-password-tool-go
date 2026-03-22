package reporter

import (
	"encoding/json"
	"os"
	"time"
)

// Report はJSONレポートの構造
type Report struct {
	GeneratedAt time.Time  `json:"generatedAt"`
	Statistics  Statistics `json:"statistics"`
	Results     []Result   `json:"results"`
}

// GenerateJSON はJSONレポートを生成
func GenerateJSON(filename string, results []Result, total int) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	stats := calculateStats(results)
	stats.Total = total

	report := Report{
		GeneratedAt: time.Now(),
		Statistics:  stats,
		Results:     results,
	}

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}
