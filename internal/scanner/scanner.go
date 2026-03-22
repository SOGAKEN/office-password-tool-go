package scanner

import (
	"os"
	"path/filepath"
	"strings"
)

// Scanner はファイルスキャナー
type Scanner struct {
	extensions map[string]bool
}

// New は新しいScannerを作成
func New() *Scanner {
	return &Scanner{
		extensions: map[string]bool{
			".doc":  true,
			".docx": true,
			".docm": true,
			".xls":  true,
			".xlsx": true,
			".xlsm": true,
			".xlsb": true,
			".ppt":  true,
			".pptx": true,
			".pptm": true,
		},
	}
}

// Scan は指定ディレクトリ内のOfficeファイルをスキャン
func (s *Scanner) Scan(dir string, recursive bool) ([]string, error) {
	var files []string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if info.IsDir() {
			if !recursive && path != dir {
				return filepath.SkipDir
			}
			return nil
		}

		if strings.HasPrefix(info.Name(), "~$") {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if s.extensions[ext] {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}
