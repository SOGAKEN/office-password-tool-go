package office

import (
	"fmt"
	"strings"
)

// AlreadyProtectedError はすでにパスワードが設定されているエラー
type AlreadyProtectedError struct {
	FilePath string
}

func (e *AlreadyProtectedError) Error() string {
	return fmt.Sprintf("already protected: %s", e.FilePath)
}

// IsAlreadyProtected はエラーが既存パスワードエラーかを判定
func IsAlreadyProtected(err error) bool {
	if _, ok := err.(*AlreadyProtectedError); ok {
		return true
	}
	return false
}

// IsFileLocked はファイルがロックされているかを判定
func IsFileLocked(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return strings.Contains(errStr, "0x800A03EC") ||
		strings.Contains(errStr, "is locked for editing") ||
		strings.Contains(errStr, "being used by another")
}

// IsAccessDenied はアクセス拒否エラーかを判定
func IsAccessDenied(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return strings.Contains(errStr, "access denied") ||
		strings.Contains(errStr, "Access is denied") ||
		strings.Contains(errStr, "アクセスが拒否されました")
}
