package app

import "time"

// Config はアプリケーションの設定
type Config struct {
	TargetDir  string
	Password   string
	Recursive  bool
	Workers    int
	ReportCSV  bool
	ReportJSON bool
	SkipLocked bool
	RetryCount int
	RetryDelay time.Duration
}
