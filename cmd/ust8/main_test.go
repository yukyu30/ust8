package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// "Lyric=a か" を Shift_JIS で表したバイト列を含む UST
const sjisUST = "[#0000]\r\nLyric=a \x82\xa9\r\n"

func ust8(t *testing.T, stdin string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

func writeSample(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(sjisUST), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestConvertsStdinToStdout(t *testing.T) {
	code, out, _ := ust8(t, sjisUST)
	if code != 0 || out != "[#0000]\r\nLyric=a か\r\n" {
		t.Fatalf("code=%d out=%q", code, out)
	}
	code, out, _ = ust8(t, sjisUST, "-t")
	if code != 0 || out != "[#0000]\r\nLyric=か\r\n" {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestWritesNextToSourceWithSuffix(t *testing.T) {
	dir := t.TempDir()
	src := writeSample(t, dir, "曲.ust")
	// オプションはファイル名の後ろに書いてもよい
	code, _, errOut := ust8(t, "", src, "--tandokuon")
	if code != 0 {
		t.Fatalf("code=%d stderr=%s", code, errOut)
	}
	if got := readFile(t, filepath.Join(dir, "曲_utf8.ust")); got != "[#0000]\r\nLyric=か\r\n" {
		t.Fatalf("got %q", got)
	}
	if readFile(t, src) != sjisUST {
		t.Fatal("元のファイルが変わった")
	}
}

func TestSkipsExistingFileUnlessForced(t *testing.T) {
	dir := t.TempDir()
	src := writeSample(t, dir, "a.ust")
	target := filepath.Join(dir, "a_utf8.ust")
	os.WriteFile(target, []byte("old"), 0o644)

	code, _, errOut := ust8(t, "", src)
	if code != 1 || !strings.Contains(errOut, "--force") || readFile(t, target) != "old" {
		t.Fatalf("code=%d stderr=%s", code, errOut)
	}
	code, _, _ = ust8(t, "", "-f", src)
	if code != 0 || readFile(t, target) != "[#0000]\r\nLyric=a か\r\n" {
		t.Fatalf("code=%d", code)
	}
}

func TestOutDirAndCustomSuffix(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	a, b := writeSample(t, dir, "a.ust"), writeSample(t, dir, "b.ust")
	code, _, errOut := ust8(t, "", "-o", out, "-s", "", a, b)
	if code != 0 {
		t.Fatalf("code=%d stderr=%s", code, errOut)
	}
	for _, name := range []string{"a.ust", "b.ust"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStdoutOption(t *testing.T) {
	src := writeSample(t, t.TempDir(), "a.ust")
	code, out, _ := ust8(t, "", "--stdout", src)
	if code != 0 || out != "[#0000]\r\nLyric=a か\r\n" {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestReportsMissingFileAndContinues(t *testing.T) {
	dir := t.TempDir()
	src := writeSample(t, dir, "a.ust")
	code, _, errOut := ust8(t, "", filepath.Join(dir, "none.ust"), src)
	if code != 1 || !strings.Contains(errOut, "none.ust") {
		t.Fatalf("code=%d stderr=%s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "a_utf8.ust")); err != nil {
		t.Fatal("後ろのファイルも変換されるはず")
	}
}

func TestDoubleDashTreatsRestAsFiles(t *testing.T) {
	dir := t.TempDir()
	writeSample(t, dir, "-t.ust")
	t.Chdir(dir)
	code, _, errOut := ust8(t, "", "--", "-t.ust")
	if code != 0 {
		t.Fatalf("code=%d stderr=%s", code, errOut)
	}
	if got := readFile(t, "-t_utf8.ust"); got != "[#0000]\r\nLyric=a か\r\n" {
		t.Fatalf("got %q（-t がオプションとして読まれた）", got)
	}
}

func TestRejectsBadSuffixAndUnknownFlag(t *testing.T) {
	if code, _, _ := ust8(t, "", "-s", "a/b", "x.ust"); code != 2 {
		t.Fatalf("code=%d", code)
	}
	if code, _, _ := ust8(t, "", "--nope"); code != 2 {
		t.Fatalf("code=%d", code)
	}
}

func TestHelpAndVersion(t *testing.T) {
	if code, out, _ := ust8(t, "", "--help"); code != 0 || !strings.Contains(out, "使い方") {
		t.Fatalf("code=%d", code)
	}
	if code, out, _ := ust8(t, "", "-v"); code != 0 || !strings.HasPrefix(out, "ust8 ") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}
