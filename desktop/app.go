package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	ust8core "github.com/yukyu30/ust8/ust8-core"
)

// App は画面から呼ぶ関数をまとめたもの。ファイルの読み書きとダイアログはすべてここで行う。
type App struct {
	ctx context.Context
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Document は ust8core.Document に、ファイルの情報を足したもの。
type Document struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
	ust8core.Document
}

// SaveItem は保存するファイル 1 つ分。
type SaveItem struct {
	SourcePath string `json:"sourcePath"`
	Text       string `json:"text"`
}

// BatchReport はまとめて保存した結果。
type BatchReport struct {
	// Saved は保存できたファイルの、元のパス。
	Saved []string `json:"saved"`
	// Skipped は保存先に同じ名前のファイルがあって飛ばしたファイルの名前。
	Skipped []string `json:"skipped"`
	// Failed は書き込みに失敗したファイルの名前。
	Failed []string `json:"failed"`
}

// PickFiles はファイルを選ぶダイアログを出し、選ばれたパスを返す。
func (a *App) PickFiles() ([]string, error) {
	paths, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "UST ファイルを選ぶ",
		Filters: []runtime.FileFilter{
			{DisplayName: "UST / テキスト (*.ust, *.txt)", Pattern: "*.ust;*.txt"},
			{DisplayName: "すべてのファイル", Pattern: "*"},
		},
	})
	if paths == nil {
		paths = []string{}
	}
	return paths, err
}

// ReadDocument はファイルを読み、文字コードを判定して UTF-8 の本文にする。
func (a *App) ReadDocument(path string) (Document, error) {
	name := filepath.Base(path)
	info, err := os.Stat(path)
	if err != nil {
		return Document{}, fmt.Errorf("%s を開けません: %w", name, err)
	}
	if info.IsDir() {
		return Document{}, fmt.Errorf("%s はフォルダです", name)
	}
	if info.Size() > ust8core.MaxFileBytes {
		return Document{}, fmt.Errorf("%s は大きすぎます（%dMBまで）", name, ust8core.MaxFileBytes/1024/1024)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Document{}, fmt.Errorf("%s を読めません: %w", name, err)
	}
	return Document{Path: path, Name: name, Bytes: info.Size(), Document: ust8core.Read(raw)}, nil
}

// SaveDocument は保存ダイアログを出し、選ばれた場所へ UTF-8 で書き出す。キャンセルされたら空文字。
func (a *App) SaveDocument(item SaveItem, suffix string) (string, error) {
	if err := ust8core.CheckSuffix(suffix); err != nil {
		return "", err
	}
	target, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:            "保存する",
		DefaultDirectory: filepath.Dir(item.SourcePath),
		DefaultFilename:  ust8core.OutputFileName(item.SourcePath, suffix),
	})
	if err != nil || target == "" {
		return "", err
	}
	if err := os.WriteFile(target, []byte(item.Text), 0o644); err != nil {
		return "", fmt.Errorf("保存できません: %w", err)
	}
	return target, nil
}

// SaveAll は保存先のフォルダを選んでもらい、まとめて UTF-8 で書き出す。
// 同じ名前のファイルがすでにあるときは上書きせずに飛ばす。キャンセルされたら nil。
func (a *App) SaveAll(items []SaveItem, suffix string) (*BatchReport, error) {
	if err := ust8core.CheckSuffix(suffix); err != nil {
		return nil, err
	}
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                "保存先のフォルダを選ぶ",
		CanCreateDirectories: true,
	})
	if err != nil || dir == "" {
		return nil, err
	}
	return saveInto(dir, items, suffix), nil
}

func saveInto(dir string, items []SaveItem, suffix string) *BatchReport {
	report := &BatchReport{Saved: []string{}, Skipped: []string{}, Failed: []string{}}
	for _, item := range items {
		name := filepath.Base(item.SourcePath)
		target := filepath.Join(dir, ust8core.OutputFileName(item.SourcePath, suffix))
		err := writeNew(target, item.Text)
		switch {
		case err == nil:
			report.Saved = append(report.Saved, item.SourcePath)
		case errors.Is(err, fs.ErrExist):
			report.Skipped = append(report.Skipped, name)
		default:
			report.Failed = append(report.Failed, name)
		}
	}
	return report
}

// writeNew はファイルがまだないときだけ書き出す。
func writeNew(target, text string) error {
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
