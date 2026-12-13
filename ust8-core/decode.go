package ust8core

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/unicode"
)

// 判定した文字コードの名前。
const (
	EncodingShiftJIS = "Shift_JIS"
	EncodingUTF8     = "UTF-8"
	EncodingUTF16LE  = "UTF-16LE"
	EncodingUTF16BE  = "UTF-16BE"
)

// Decoded は UTF-8 に直した本文と、元の文字コードです。
type Decoded struct {
	Text string
	// Encoding は判定した文字コードの名前（Encoding* のどれか）。
	Encoding string
	// Lossy は、読めないバイトがあり一部を U+FFFD に置き換えたとき true。
	Lossy bool
}

var (
	bomUTF8    = []byte{0xEF, 0xBB, 0xBF}
	bomUTF16LE = []byte{0xFF, 0xFE}
	bomUTF16BE = []byte{0xFE, 0xFF}
)

// Decode は BOM があればそれに従い、なければ UTF-8 として読めるかを試し、
// だめなら Shift_JIS（Windows-31J）とみなして UTF-8 の文字列にします。
func Decode(raw []byte) Decoded {
	switch {
	case bytes.HasPrefix(raw, bomUTF8):
		text := string(raw[len(bomUTF8):])
		if utf8.ValidString(text) {
			return Decoded{Text: text, Encoding: EncodingUTF8}
		}
		return Decoded{Text: strings.ToValidUTF8(text, "�"), Encoding: EncodingUTF8, Lossy: true}
	case bytes.HasPrefix(raw, bomUTF16LE):
		return decodeWith(unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM), raw[2:], EncodingUTF16LE)
	case bytes.HasPrefix(raw, bomUTF16BE):
		return decodeWith(unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM), raw[2:], EncodingUTF16BE)
	case utf8.Valid(raw):
		return Decoded{Text: string(raw), Encoding: EncodingUTF8}
	default:
		return decodeWith(japanese.ShiftJIS, raw, EncodingShiftJIS)
	}
}

// decodeWith は読めないバイトを U+FFFD に置き換えながら読む。
// 元が UTF-8 でない以上、U+FFFD が出てくるのは置き換えたときだけとみなす。
func decodeWith(enc encoding.Encoding, raw []byte, name string) Decoded {
	out, err := enc.NewDecoder().Bytes(raw)
	if err != nil {
		// x/text のデコーダーは壊れたバイトを U+FFFD にして続けるので、ここには来ない想定
		return Decoded{Text: strings.ToValidUTF8(string(raw), "�"), Encoding: name, Lossy: true}
	}
	text := string(out)
	return Decoded{Text: text, Encoding: name, Lossy: strings.ContainsRune(text, utf8.RuneError)}
}
