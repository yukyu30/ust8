package ust8core

// Document は読み込んだ UST ファイルを、画面や CLI で使いやすい形にしたものです。
type Document struct {
	Encoding string `json:"encoding"`
	Lossy    bool   `json:"lossy"`
	Notes    int    `json:"notes"`
	// Text は UTF-8 に直した本文。
	Text string `json:"text"`
	// Tandokuon はさらに連続音を単独音に直した本文。
	Tandokuon string `json:"tandokuon"`
	// Changed は Tandokuon で書き換わった行の番号（0 始まり）。
	Changed []int `json:"changed"`
}

// Read はファイルの中身から Document を作ります。
func Read(raw []byte) Document {
	decoded := Decode(raw)
	tandokuon := ToTandokuon(decoded.Text)
	return Document{
		Encoding:  decoded.Encoding,
		Lossy:     decoded.Lossy,
		Notes:     CountNotes(decoded.Text),
		Text:      decoded.Text,
		Tandokuon: tandokuon.Text,
		Changed:   tandokuon.Changed,
	}
}

// Output は保存する本文を返します。tandokuon が true なら単独音に直したもの。
func (d Document) Output(tandokuon bool) string {
	if tandokuon {
		return d.Tandokuon
	}
	return d.Text
}

// MaxFileBytes より大きいファイルは、テキストではないものを誤って開いたとみなして断ります。
const MaxFileBytes = 16 * 1024 * 1024
