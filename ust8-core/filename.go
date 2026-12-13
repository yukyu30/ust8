package ust8core

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// DefaultSuffix は保存するファイル名の末尾に、初めにつける文字です。
const DefaultSuffix = "_utf8"

// MaxSuffixChars は末尾につける文字の上限（文字数）です。
const MaxSuffixChars = 64

// ファイル名に使えない文字。Windows の決まりに合わせ、どの OS でも同じ名前で保存できるようにする。
const forbiddenInFileName = `/\:*?"<>|`

// CheckSuffix はファイル名の末尾につける文字として使えるかを確かめます。空でもかまいません。
func CheckSuffix(suffix string) error {
	if utf8.RuneCountInString(suffix) > MaxSuffixChars {
		return fmt.Errorf("末尾につける文字は%d文字までです", MaxSuffixChars)
	}
	for _, r := range suffix {
		if unicode.IsControl(r) || strings.ContainsRune(forbiddenInFileName, r) {
			return errors.New("末尾につける文字に、ファイル名に使えない文字が含まれています")
		}
	}
	return nil
}

// OutputFileName は拡張子の前に suffix を足した名前を返します。
// `song.ust` と `_utf8` なら `song_utf8.ust`。
func OutputFileName(source, suffix string) string {
	name := filepath.Base(source)
	ext := filepath.Ext(name)
	if ext == name { // `.ust` のように拡張子しかない名前は、全体を名前とみなす
		ext = ""
	}
	return strings.TrimSuffix(name, ext) + suffix + ext
}
