package office

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// Protector はOfficeファイルの保護を行う
type Protector struct {
	mu sync.Mutex
}

// NewProtector は新しいProtectorを作成
func NewProtector() *Protector {
	return &Protector{}
}

// ProtectFile はファイルにパスワード保護を設定
func (p *Protector) ProtectFile(filePath, password string) error {
	// COMの初期化はSTAスレッドで行う必要がある
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".doc", ".docx", ".docm":
		return p.protectWord(filePath, password)
	case ".xls", ".xlsx", ".xlsm", ".xlsb":
		return p.protectExcel(filePath, password)
	case ".ppt", ".pptx", ".pptm":
		return p.protectPowerPoint(filePath, password)
	default:
		return fmt.Errorf("unsupported file type: %s", ext)
	}
}

func (p *Protector) protectWord(filePath, password string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	ole.CoInitialize(0)
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject("Word.Application")
	if err != nil {
		return fmt.Errorf("Word.Application作成エラー: %w", err)
	}
	defer unknown.Release()

	word, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer word.Release()

	oleutil.PutProperty(word, "Visible", false)
	oleutil.PutProperty(word, "DisplayAlerts", 0)

	docs := oleutil.MustGetProperty(word, "Documents").ToIDispatch()
	defer docs.Release()

	doc, err := oleutil.CallMethod(docs, "Open", filePath, false, false)
	if err != nil {
		oleutil.CallMethod(word, "Quit", false)
		return fmt.Errorf("ファイルオープンエラー: %w", err)
	}
	docDisp := doc.ToIDispatch()
	defer docDisp.Release()

	hasPassword := oleutil.MustGetProperty(docDisp, "HasPassword").Value().(bool)
	writePassword := oleutil.MustGetProperty(docDisp, "WritePassword").ToString()

	if hasPassword || writePassword != "" {
		oleutil.CallMethod(docDisp, "Close", false)
		oleutil.CallMethod(word, "Quit", false)
		return &AlreadyProtectedError{filePath}
	}

	_, err = oleutil.CallMethod(docDisp, "SaveAs2",
		filePath,
		nil,
		false,
		"",
		false,
		password,
	)

	if err != nil {
		oleutil.CallMethod(docDisp, "Close", false)
		oleutil.CallMethod(word, "Quit", false)
		return err
	}

	oleutil.CallMethod(docDisp, "Close", false)
	oleutil.CallMethod(word, "Quit", false)

	return nil
}

func (p *Protector) protectExcel(filePath, password string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	ole.CoInitialize(0)
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject("Excel.Application")
	if err != nil {
		return fmt.Errorf("Excel.Application作成エラー: %w", err)
	}
	defer unknown.Release()

	excel, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer excel.Release()

	oleutil.PutProperty(excel, "Visible", false)
	oleutil.PutProperty(excel, "DisplayAlerts", false)

	workbooks := oleutil.MustGetProperty(excel, "Workbooks").ToIDispatch()
	defer workbooks.Release()

	workbook, err := oleutil.CallMethod(workbooks, "Open",
		filePath,
		nil,
		false,
	)
	if err != nil {
		oleutil.CallMethod(excel, "Quit")
		return fmt.Errorf("ファイルオープンエラー: %w", err)
	}
	wbDisp := workbook.ToIDispatch()
	defer wbDisp.Release()

	hasPassword := oleutil.MustGetProperty(wbDisp, "HasPassword").Value().(bool)
	writeResPassword := oleutil.MustGetProperty(wbDisp, "WritePassword").ToString()

	if hasPassword || writeResPassword != "" {
		oleutil.CallMethod(wbDisp, "Close", false)
		oleutil.CallMethod(excel, "Quit")
		return &AlreadyProtectedError{filePath}
	}

	fileFormat := oleutil.MustGetProperty(wbDisp, "FileFormat")
	_, err = oleutil.CallMethod(wbDisp, "SaveAs",
		filePath,
		fileFormat,
		"",
		password,
		false,
		false,
	)

	if err != nil {
		oleutil.CallMethod(wbDisp, "Close", false)
		oleutil.CallMethod(excel, "Quit")
		return err
	}

	oleutil.CallMethod(wbDisp, "Close", false)
	oleutil.CallMethod(excel, "Quit")

	return nil
}

func (p *Protector) protectPowerPoint(filePath, password string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	ole.CoInitialize(0)
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject("PowerPoint.Application")
	if err != nil {
		return fmt.Errorf("PowerPoint.Application作成エラー: %w", err)
	}
	defer unknown.Release()

	ppt, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer ppt.Release()

	presentations := oleutil.MustGetProperty(ppt, "Presentations").ToIDispatch()
	defer presentations.Release()

	pres, err := oleutil.CallMethod(presentations, "Open",
		filePath,
		0,
		0,
		-1,
	)
	if err != nil {
		oleutil.CallMethod(ppt, "Quit")
		return fmt.Errorf("ファイルオープンエラー: %w", err)
	}
	presDisp := pres.ToIDispatch()
	defer presDisp.Release()

	currentPassword := oleutil.MustGetProperty(presDisp, "Password").ToString()
	writePassword := oleutil.MustGetProperty(presDisp, "WritePassword").ToString()

	if currentPassword != "" || writePassword != "" {
		oleutil.CallMethod(presDisp, "Close")
		oleutil.CallMethod(ppt, "Quit")
		return &AlreadyProtectedError{filePath}
	}

	oleutil.PutProperty(presDisp, "Password", password)

	_, err = oleutil.CallMethod(presDisp, "Save")
	if err != nil {
		oleutil.CallMethod(presDisp, "Close")
		oleutil.CallMethod(ppt, "Quit")
		return err
	}

	oleutil.CallMethod(presDisp, "Close")
	oleutil.CallMethod(ppt, "Quit")

	return nil
}
