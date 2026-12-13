// Package ust8core は ust8 の desktop と CLI が共通で使う変換処理です。
//
// UST ファイル（UTAU の楽譜）の文字コードを判定して UTF-8 に直し、
// 必要なら連続音の歌詞（`a か`）を単独音（`か`）に書き換えます。
// ファイルにもウィンドウにも触れない、純粋な関数だけを置きます。
package ust8core
