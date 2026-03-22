# Office Password Protection Tool (Go)

Go による Office ファイル（Word/Excel/PowerPoint）パスワード保護ツール

## 特徴

- **単一実行ファイル**: .NET Framework 不要
- **高速並列処理**: Goroutine による効率的な処理
- **設定ファイル**: config.yaml で柔軟に設定可能
- **レポート出力**: CSV/JSON 形式で処理結果を出力

## 対応ファイル形式

- Word: .doc, .docx, .docm
- Excel: .xls, .xlsx, .xlsm, .xlsb
- PowerPoint: .ppt, .pptx, .pptm

## ビルド

### Windows

```cmd
build-windows.bat
```

### 手動ビルド

```bash
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 go build -ldflags="-w -s" -o office-password-tool.exe ./cmd/office-password-tool
```

### 必要環境

- Go 1.21 以降
- Windows（COM オートメーション使用のため）

## 使用方法

1. `office-password-tool.exe` と同じフォルダに `Target` フォルダを作成
2. `Target` フォルダ内にパスワード保護したい Office ファイルを配置
3. `office-password-tool.exe` を実行
4. 確認メッセージが表示されたら `Y` を入力して Enter

## 設定

`config.yaml` で以下の設定が可能:

```yaml
target: "./Target"       # 対象フォルダ
password: "Password123"  # 設定するパスワード
recursive: true          # サブフォルダを含める
workers: 5               # 並列ワーカー数
report_csv: true         # CSV レポート出力
report_json: true        # JSON レポート出力
skip_locked: true        # ロックファイルをスキップ
retry_count: 1           # リトライ回数
retry_delay: "1.5s"      # リトライ間隔
```

## 実行要件

- Windows 10/11
- Microsoft Office 2013 以降

## 注意事項

- 編集保護のためのパスワード設定であり、暗号化ではありません
- 処理前にファイルのバックアップを推奨します
