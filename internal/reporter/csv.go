package reporter

import (
	"encoding/csv"
	"fmt"
	"os"
)

// GenerateCSV はCSVレポートを生成
func GenerateCSV(filename string, results []Result) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// BOM for Excel compatibility
	file.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{"ファイルパス", "結果", "エラーメッセージ", "処理日時"}
	if err := writer.Write(header); err != nil {
		return err
	}

	for _, result := range results {
		row := []string{
			result.FilePath,
			result.Status,
			result.ErrorMessage,
			result.ProcessedAt.Format("2006-01-02 15:04:05"),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	stats := calculateStats(results)
	writer.Write([]string{})
	writer.Write([]string{"統計情報"})
	writer.Write([]string{"成功", fmt.Sprintf("%d", stats.Success)})
	writer.Write([]string{"スキップ", fmt.Sprintf("%d", stats.Skipped)})
	writer.Write([]string{"失敗", fmt.Sprintf("%d", stats.Failed)})
	writer.Write([]string{"ロック", fmt.Sprintf("%d", stats.Locked)})
	writer.Write([]string{"合計", fmt.Sprintf("%d", stats.Total)})

	return nil
}
