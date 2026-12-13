# ust8

Shift_JIS で書かれた UST ファイル（UTAU の楽譜）を UTF-8 に変換するソフトウェアです。
必要なら、連続音の歌詞（`a か`）を単独音（`か`）に直してから保存できます。

ust8 には 2 つの使い方があります。

- **ust8 desktop**: ファイルをドロップして、変わる行を確かめながら保存するアプリ
- **ust8 CLI**: ターミナルやスクリプトからまとめて変換するコマンド

どちらも、変換処理は共通のパッケージ **ust8-core** を使っています。

## できること

- 文字コードを自動で判定する（Shift_JIS（Windows-31J）/ UTF-8 / BOM 付きの UTF-8・UTF-16）
- 連続音の歌詞を単独音に変換する
- 元のファイルと同じ場所に `名前_utf8.ust` を書き出す（末尾の文字は変えられます）
- 同じ名前のファイルがあるときは、上書きせずに飛ばす

改行コードは元のまま保ち、BOM なしの UTF-8 で書き出します。

## CLI

### 入れ方

```bash
brew install yukyu30/tap/ust8
```

Go があれば、次の方法でも入れられます。

```bash
go install github.com/yukyu30/ust8/cmd/ust8@latest
```

### 使い方

```bash
ust8 song.ust
```

`song_utf8.ust` が同じフォルダにできます。

```bash
ust8 --tandokuon *.ust
```

連続音を単独音に直してから書き出します。

```bash
ust8 -o out -s "" *.ust
```

`out` フォルダに、元と同じ名前で書き出します。

```bash
ust8 < song.ust > song_utf8.ust
```

ファイルを渡さないときは、標準入力を読んで標準出力に書き出します。

| オプション | 説明 |
| --- | --- |
| `-t`, `--tandokuon` | 連続音の歌詞（`a か`）を単独音（`か`）に直す |
| `-s`, `--suffix 文字` | ファイル名の末尾につける文字（初期値: `_utf8`） |
| `-o`, `--out-dir DIR` | 書き出すフォルダ（初期値: 元のファイルと同じ場所） |
| `-f`, `--force` | 同じ名前のファイルがあっても上書きする |
| `--stdout` | ファイルに書かず、標準出力に書き出す |
| `-q`, `--quiet` | うまくいったときは何も表示しない |
| `-v`, `--version` | バージョンを表示する |

オプションはファイル名の前後どちらに書いてもかまいません。`--` より後ろはすべてファイル名として扱います。
変換できなかったファイルがあると、終了コード 1 で終わります（ほかのファイルは続けて変換します）。

## desktop

[Releases](https://github.com/yukyu30/ust8/releases) から、使っている OS のものをダウンロードしてください。

- ファイルを選ぶか、ウィンドウにドロップして読み込む（複数まとめて読み込めます）
- 単独音に変換するとき、変わる行を保存前に画面で確認できる
- 1 つずつ保存するか、フォルダを選んでまとめて保存する
- ファイル名の末尾につける文字は、次に開いたときも残る

## 構成

```
ust8-core/           変換処理（package ust8core）。文字コードの判定・単独音への変換・保存する名前
cmd/ust8/            CLI
desktop/             デスクトップアプリ（Wails v2。go.mod は別）
  main.go            ウィンドウの設定
  app.go             画面から呼ぶ関数（ファイルの読み書きとダイアログ）
  frontend/dist/     画面（ビルド不要の HTML / CSS / JavaScript）
.goreleaser.yaml     CLI のリリースと Homebrew の設定
```

ust8-core はファイルにもウィンドウにも触れない純粋な関数だけを持ち、CLI と desktop の両方から使います。
desktop は Wails を使うため Go 1.26 以上が必要です。依存を CLI に持ち込まないよう、別のモジュールにしています。

## 開発

必要なもの:

- [Go](https://go.dev/dl/)（CLI と ust8-core は 1.24 以上、desktop は 1.26 以上）
- desktop を動かすときは [Wails v2 の CLI](https://wails.io/docs/gettingstarted/installation) と、Linux なら `libgtk-3-dev` / `libwebkit2gtk-4.1-dev`

CLI と ust8-core のテスト:

```bash
go test ./...
```

CLI を手元で動かす:

```bash
go run ./cmd/ust8 --help
```

desktop を開発モードで動かす（`desktop` フォルダで実行します）:

```bash
wails dev
```

desktop をビルドする（Linux では `-tags webkit2_41` をつけます）:

```bash
wails build
```

できたアプリは `desktop/build/bin/` に入ります。

## リリース

`v0.3.0` のようなタグを push すると、GitHub Actions が次のことを行います。

1. GoReleaser で CLI を macOS / Linux / Windows 向けにビルドし、GitHub Releases に載せる
2. `yukyu30/homebrew-tap` の Cask を更新する
3. desktop を macOS / Windows / Linux 向けにビルドし、同じリリースに添付する

Homebrew の更新には、次の準備が必要です。

- `yukyu30/homebrew-tap` リポジトリを作っておく
- そこへ書き込めるトークンを、このリポジトリの Secrets に `HOMEBREW_TAP_GITHUB_TOKEN` として登録する

## 依存関係

| 使う場所 | 名前 | 用途 |
| --- | --- | --- |
| ust8-core | `golang.org/x/text` | Shift_JIS と UTF-16 の読み取り |
| desktop | `github.com/wailsapp/wails/v2` | アプリの土台・ダイアログ・ドラッグ＆ドロップ |
| リリース | GoReleaser | CLI のビルドと Homebrew の Cask |

## ライセンス

[MIT](LICENSE)
