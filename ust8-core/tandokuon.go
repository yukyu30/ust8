package ust8core

import "strings"

const lyricPrefix = "Lyric="

// Tandokuon は単独音に直した本文と、書き換えた行です。
type Tandokuon struct {
	Text string
	// Changed は書き換えた行の番号（0 始まり、"\n" 区切り）。
	Changed []int
}

// ToTandokuon は `Lyric=a か` のような連続音の歌詞から先頭の母音部分を取り除き、
// `Lyric=か` にします。改行コードとそれ以外の行はそのまま残します。
func ToTandokuon(text string) Tandokuon {
	var out strings.Builder
	out.Grow(len(text))
	changed := []int{}
	index := 0
	for line := range strings.Lines(text) {
		if rest, ok := stripVowelPrefix(line); ok {
			out.WriteString(lyricPrefix)
			out.WriteString(rest)
			changed = append(changed, index)
		} else {
			out.WriteString(line)
		}
		index++
	}
	return Tandokuon{Text: out.String(), Changed: changed}
}

// stripVowelPrefix は連続音の歌詞行なら、母音部分と空白を除いた残り（改行を含む）を返す。
func stripVowelPrefix(line string) (string, bool) {
	body, ok := strings.CutPrefix(line, lyricPrefix)
	if !ok {
		return "", false
	}
	prefix, rest, ok := strings.Cut(body, " ")
	if !ok || prefix == "" {
		return "", false
	}
	for i := 0; i < len(prefix); i++ {
		if b := prefix[i]; b != '-' && (b < 'a' || b > 'z') {
			return "", false
		}
	}
	for _, r := range rest {
		return rest, isKana(r)
	}
	return "", false
}

// isKana はひらがな（ぁ〜ゖ）かカタカナ（ァ〜ヺ）。
func isKana(r rune) bool {
	return (r >= 'ぁ' && r <= 'ゖ') || (r >= 'ァ' && r <= 'ヺ')
}

// CountNotes は UST のノート数（`[#0000]` のような数字だけのセクション見出しの数）を返します。
func CountNotes(text string) int {
	n := 0
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\r\n")
		id, ok := strings.CutPrefix(line, "[#")
		if !ok {
			continue
		}
		id, ok = strings.CutSuffix(id, "]")
		if ok && id != "" && strings.Trim(id, "0123456789") == "" {
			n++
		}
	}
	return n
}
