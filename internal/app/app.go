package app

import (
	"fmt"
	"log"
	"path/filepath"
	"sync"
	"time"

	"github.com/SOGAKEN/office-password-tool-go/internal/office"
	"github.com/SOGAKEN/office-password-tool-go/internal/reporter"
	"github.com/SOGAKEN/office-password-tool-go/internal/scanner"
)

// App はアプリケーションのメインロジック
type App struct {
	config     Config
	protector  *office.Protector
	scanner    *scanner.Scanner
	results    []reporter.Result
	resultsMux sync.Mutex
	stats      struct {
		Total   int
		Success int
		Skipped int
		Failed  int
		Locked  int
	}
}

// New は新しいAppインスタンスを作成
func New(config Config) *App {
	return &App{
		config:    config,
		protector: office.NewProtector(),
		scanner:   scanner.New(),
		results:   make([]reporter.Result, 0),
	}
}

// Run はアプリケーションを実行
func (a *App) Run() error {
	// ファイルをスキャン
	files, err := a.scanner.Scan(a.config.TargetDir, a.config.Recursive)
	if err != nil {
		return fmt.Errorf("ファイルスキャンエラー: %w", err)
	}

	a.stats.Total = len(files)
	if a.stats.Total == 0 {
		fmt.Println("処理対象のOfficeファイルが見つかりませんでした。")
		return nil
	}

	fmt.Printf("処理対象: %d ファイル\n\n", a.stats.Total)

	// ワーカープールで処理
	filesChan := make(chan string, len(files))
	var wg sync.WaitGroup

	// ワーカーを起動
	for i := 0; i < a.config.Workers; i++ {
		wg.Add(1)
		go a.worker(&wg, filesChan)
	}

	// ファイルをキューに追加
	for _, file := range files {
		filesChan <- file
	}
	close(filesChan)

	// すべての処理が完了するまで待機
	wg.Wait()

	// 統計を表示
	a.printStats()

	// レポートを生成
	if err := a.generateReports(); err != nil {
		log.Printf("レポート生成エラー: %v", err)
	}

	return nil
}

func (a *App) worker(wg *sync.WaitGroup, files <-chan string) {
	defer wg.Done()

	for filePath := range files {
		result := a.processFile(filePath)

		a.resultsMux.Lock()
		a.results = append(a.results, result)
		a.updateStats(result.Status)
		a.resultsMux.Unlock()

		// 進捗表示
		a.printProgress(filePath, result)
	}
}

func (a *App) processFile(filePath string) reporter.Result {
	result := reporter.Result{
		FilePath:    filePath,
		ProcessedAt: time.Now(),
	}

	// リトライループ
	for attempt := 0; attempt <= a.config.RetryCount; attempt++ {
		if attempt > 0 {
			time.Sleep(a.config.RetryDelay)
			log.Printf("リトライ %d/%d: %s", attempt, a.config.RetryCount, filepath.Base(filePath))
		}

		err := a.protector.ProtectFile(filePath, a.config.Password)
		if err == nil {
			result.Status = "Success"
			return result
		}

		// エラーの種類を判定
		switch {
		case office.IsAlreadyProtected(err):
			result.Status = "Skipped"
			result.ErrorMessage = "既にパスワードが設定されています"
			return result
		case office.IsFileLocked(err):
			if a.config.SkipLocked {
				result.Status = "Locked"
				result.ErrorMessage = "ファイルがロックされています"
				return result
			}
		case office.IsAccessDenied(err):
			result.Status = "AccessDenied"
			result.ErrorMessage = "アクセスが拒否されました"
			return result
		}

		// 最後の試行でもエラーの場合
		if attempt == a.config.RetryCount {
			result.Status = "Failed"
			result.ErrorMessage = err.Error()
		}
	}

	return result
}

func (a *App) updateStats(status string) {
	switch status {
	case "Success":
		a.stats.Success++
	case "Skipped":
		a.stats.Skipped++
	case "Failed", "AccessDenied":
		a.stats.Failed++
	case "Locked":
		a.stats.Locked++
	}
}

func (a *App) printProgress(filePath string, result reporter.Result) {
	processed := a.stats.Success + a.stats.Skipped + a.stats.Failed + a.stats.Locked
	percent := processed * 100 / a.stats.Total

	status := "✓"
	if result.Status != "Success" {
		status = "✗"
	}

	fmt.Printf("[%3d%%] %s %s - %s\n",
		percent,
		status,
		filepath.Base(filePath),
		result.Status)
}

func (a *App) printStats() {
	fmt.Println("\n=====================================")
	fmt.Println("処理結果:")
	fmt.Printf("  成功: %d\n", a.stats.Success)
	fmt.Printf("  スキップ: %d\n", a.stats.Skipped)
	fmt.Printf("  失敗: %d\n", a.stats.Failed)
	fmt.Printf("  ロック: %d\n", a.stats.Locked)
	fmt.Printf("  合計: %d\n", a.stats.Total)
	fmt.Println("=====================================")
}

func (a *App) generateReports() error {
	timestamp := time.Now().Format("20060102_150405")

	if a.config.ReportCSV {
		csvFile := fmt.Sprintf("report_%s.csv", timestamp)
		if err := reporter.GenerateCSV(csvFile, a.results); err != nil {
			return fmt.Errorf("CSV生成エラー: %w", err)
		}
		fmt.Printf("\nCSVレポート: %s\n", csvFile)
	}

	if a.config.ReportJSON {
		jsonFile := fmt.Sprintf("report_%s.json", timestamp)
		if err := reporter.GenerateJSON(jsonFile, a.results, a.stats.Total); err != nil {
			return fmt.Errorf("JSON生成エラー: %w", err)
		}
		fmt.Printf("JSONレポート: %s\n", jsonFile)
	}

	return nil
}
