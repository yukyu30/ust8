package ust8core

import (
	"slices"
	"strings"
	"testing"
)

func TestDecodesShiftJIS(t *testing.T) {
	// "Lyric=あ" を Shift_JIS で表したバイト列
	d := Decode([]byte("Lyric=\x82\xa0\r\n"))
	if d.Text != "Lyric=あ\r\n" || d.Encoding != EncodingShiftJIS || d.Lossy {
		t.Fatalf("got %+v", d)
	}
}

func TestDecodesWindows31JExtensions(t *testing.T) {
	// ① (0x8740) は NEC 特殊文字で、Windows で作られた UST によく出てくる
	d := Decode([]byte("\x87\x40"))
	if d.Text != "①" || d.Lossy {
		t.Fatalf("got %+v", d)
	}
}

func TestKeepsUTF8AsIs(t *testing.T) {
	d := Decode([]byte("Lyric=あ\n"))
	if d.Text != "Lyric=あ\n" || d.Encoding != EncodingUTF8 || d.Lossy {
		t.Fatalf("got %+v", d)
	}
}

func TestStripsUTF8BOM(t *testing.T) {
	d := Decode([]byte("\xef\xbb\xbfLyric=a\n"))
	if d.Text != "Lyric=a\n" || d.Encoding != EncodingUTF8 {
		t.Fatalf("got %+v", d)
	}
}

func TestReadsUTF16WithBOM(t *testing.T) {
	le := Decode([]byte("\xff\xfeA\x00B\x30"))
	if le.Text != "Aあ" || le.Encoding != EncodingUTF16LE {
		t.Fatalf("got %+v", le)
	}
	be := Decode([]byte("\xfe\xff\x00A\x30B"))
	if be.Text != "Aあ" || be.Encoding != EncodingUTF16BE {
		t.Fatalf("got %+v", be)
	}
}

func TestReportsUnreadableBytes(t *testing.T) {
	// 0x82 のあとに続きのバイトがなく、Shift_JIS としても壊れている
	d := Decode([]byte("Lyric=\x82"))
	if !d.Lossy || !strings.HasSuffix(d.Text, "�") {
		t.Fatalf("got %+v", d)
	}
}

func TestConvertsVCVLyricsAndKeepsLineEndings(t *testing.T) {
	source := "[#0000]\r\nLyric=- か\r\n[#0001]\r\nLyric=a きゃ\r\n[#0002]\r\nLyric=n カ"
	got := ToTandokuon(source)
	want := "[#0000]\r\nLyric=か\r\n[#0001]\r\nLyric=きゃ\r\n[#0002]\r\nLyric=カ"
	if got.Text != want {
		t.Fatalf("text = %q", got.Text)
	}
	if !slices.Equal(got.Changed, []int{1, 3, 5}) {
		t.Fatalf("changed = %v", got.Changed)
	}
}

func TestLeavesOtherLinesUntouched(t *testing.T) {
	source := "Lyric=か\nLyric=a R\nLyric=A か\nLyric= か\nFlags=a か\nLyric=a\n"
	got := ToTandokuon(source)
	if got.Text != source || len(got.Changed) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestCountsOnlyNumberedSections(t *testing.T) {
	source := "[#VERSION]\r\n[#SETTING]\r\n[#0000]\r\nLyric=a\r\n[#0001]\r\n[#TRACKEND]\r\n"
	if n := CountNotes(source); n != 2 {
		t.Fatalf("notes = %d", n)
	}
}

func TestAddsSuffixBeforeExtension(t *testing.T) {
	cases := []struct{ source, suffix, want string }{
		{"/songs/曲.ust", "_utf8", "曲_utf8.ust"},
		{"曲.ust", "（単独音）", "曲（単独音）.ust"},
		{"notes", "_utf8", "notes_utf8"},
		{"曲.ust", "", "曲.ust"},
	}
	for _, c := range cases {
		if got := OutputFileName(c.source, c.suffix); got != c.want {
			t.Errorf("OutputFileName(%q, %q) = %q, want %q", c.source, c.suffix, got, c.want)
		}
	}
}

func TestRejectsSuffixThatCannotBeInAFileName(t *testing.T) {
	for _, ok := range []string{"", "_utf8", "（単独音）"} {
		if err := CheckSuffix(ok); err != nil {
			t.Errorf("CheckSuffix(%q) = %v", ok, err)
		}
	}
	for _, bad := range []string{"../x", `a\b`, "a:b", "a\nb", strings.Repeat("あ", 65)} {
		if CheckSuffix(bad) == nil {
			t.Errorf("CheckSuffix(%q) should fail", bad)
		}
	}
}

func TestReadBuildsDocument(t *testing.T) {
	doc := Read([]byte("[#0000]\r\nLyric=a \x82\xa9\r\n"))
	if doc.Encoding != EncodingShiftJIS || doc.Notes != 1 {
		t.Fatalf("got %+v", doc)
	}
	if doc.Output(false) != "[#0000]\r\nLyric=a か\r\n" || doc.Output(true) != "[#0000]\r\nLyric=か\r\n" {
		t.Fatalf("got %+v", doc)
	}
}
