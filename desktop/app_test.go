package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestReadDocumentConvertsShiftJIS(t *testing.T) {
	path := filepath.Join(t.TempDir(), "曲.ust")
	os.WriteFile(path, []byte("[#0000]\r\nLyric=a \x82\xa9\r\n"), 0o644)
	doc, err := (&App{}).ReadDocument(path)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Name != "曲.ust" || doc.Encoding != "Shift_JIS" || doc.Notes != 1 || doc.Tandokuon != "[#0000]\r\nLyric=か\r\n" {
		t.Fatalf("got %+v", doc)
	}
}

func TestReadDocumentRejectsFolder(t *testing.T) {
	if _, err := (&App{}).ReadDocument(t.TempDir()); err == nil {
		t.Fatal("フォルダは断るはず")
	}
}

func TestSaveIntoSkipsExistingFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a_utf8.ust"), []byte("old"), 0o644)
	report := saveInto(dir, []SaveItem{
		{SourcePath: "/songs/a.ust", Text: "new"},
		{SourcePath: "/songs/b.ust", Text: "new"},
	}, "_utf8")
	if !slices.Equal(report.Saved, []string{"/songs/b.ust"}) || !slices.Equal(report.Skipped, []string{"a.ust"}) {
		t.Fatalf("got %+v", report)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a_utf8.ust")); string(b) != "old" {
		t.Fatal("上書きしてはいけない")
	}
}
