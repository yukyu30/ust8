// ust8 は UST ファイルを UTF-8 に変換するコマンドです。
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"

	ust8core "github.com/yukyu30/ust8/ust8-core"
)

// version はリリース時に -ldflags "-X main.version=..." で埋め込む。
var version = ""

const usage = `ust8 - UST ファイル（UTAU の楽譜）を UTF-8 に変換します

使い方:
  ust8 [オプション] ファイル...
  ust8 [オプション] < 入力.ust > 出力.ust

ファイルを渡すと、元のファイルと同じ場所に「名前_utf8.ust」を書き出します。
同じ名前のファイルがあるときは、--force をつけない限り上書きせずに飛ばします。
ファイルを渡さないときは、標準入力を読んで標準出力に書き出します。

オプション:
  -t, --tandokuon      連続音の歌詞（a か）を単独音（か）に直す
  -s, --suffix 文字    ファイル名の末尾につける文字（初期値: _utf8）
  -o, --out-dir DIR    書き出すフォルダ（初期値: 元のファイルと同じ場所）
  -f, --force          同じ名前のファイルがあっても上書きする
      --stdout         ファイルに書かず、標準出力に書き出す
  -q, --quiet          うまくいったときは何も表示しない
  -v, --version        バージョンを表示する
  -h, --help           この説明を表示する
`

type options struct {
	tandokuon bool
	suffix    string
	outDir    string
	force     bool
	stdout    bool
	quiet     bool
	version   bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	opts, files, err := parseArgs(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "ust8: %v\n詳しくは ust8 --help を見てください\n", err)
		return 2
	}
	if opts.version {
		fmt.Fprintf(stdout, "ust8 %s\n", currentVersion())
		return 0
	}
	if err := ust8core.CheckSuffix(opts.suffix); err != nil {
		fmt.Fprintf(stderr, "ust8: %v\n", err)
		return 2
	}

	if len(files) == 0 {
		return convertStream(opts, stdin, stdout, stderr)
	}
	failed := false
	for _, file := range files {
		if err := convertFile(opts, file, stdout, stderr); err != nil {
			fmt.Fprintf(stderr, "ust8: %s: %v\n", file, err)
			failed = true
		}
	}
	if failed {
		return 1
	}
	return 0
}

// parseArgs はファイル名の後ろに書かれたオプションも受けつける。`--` より後ろはすべてファイル名。
func parseArgs(args []string) (options, []string, error) {
	opts := options{suffix: ust8core.DefaultSuffix}
	set := flag.NewFlagSet("ust8", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	for _, name := range []string{"t", "tandokuon"} {
		set.BoolVar(&opts.tandokuon, name, false, "")
	}
	for _, name := range []string{"s", "suffix"} {
		set.StringVar(&opts.suffix, name, opts.suffix, "")
	}
	for _, name := range []string{"o", "out-dir"} {
		set.StringVar(&opts.outDir, name, "", "")
	}
	for _, name := range []string{"f", "force"} {
		set.BoolVar(&opts.force, name, false, "")
	}
	set.BoolVar(&opts.stdout, "stdout", false, "")
	for _, name := range []string{"q", "quiet"} {
		set.BoolVar(&opts.quiet, name, false, "")
	}
	for _, name := range []string{"v", "version"} {
		set.BoolVar(&opts.version, name, false, "")
	}

	// `--` より後ろは、- で始まっていてもファイル名として扱う
	var rest []string
	for i, arg := range args {
		if arg == "--" {
			args, rest = args[:i], args[i+1:]
			break
		}
	}
	var files []string
	for {
		if err := set.Parse(args); err != nil {
			return opts, nil, err
		}
		// flag は最初のファイル名で止まるので、それを取り出して残りをもう一度読む
		args = set.Args()
		if len(args) == 0 {
			break
		}
		files = append(files, args[0])
		args = args[1:]
	}
	return opts, append(files, rest...), nil
}

func currentVersion() string {
	if version != "" {
		return version
	}
	// go install で入れたときは、モジュールのバージョンを使う
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

func convertStream(opts options, stdin io.Reader, stdout, stderr io.Writer) int {
	raw, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintf(stderr, "ust8: 標準入力を読めません: %v\n", err)
		return 1
	}
	doc := ust8core.Read(raw)
	if doc.Lossy {
		fmt.Fprintln(stderr, "ust8: 警告: 読めない文字があり、一部を「�」に置き換えました")
	}
	if _, err := io.WriteString(stdout, doc.Output(opts.tandokuon)); err != nil {
		fmt.Fprintf(stderr, "ust8: 書き出せません: %v\n", err)
		return 1
	}
	return 0
}

func convertFile(opts options, file string, stdout, stderr io.Writer) error {
	info, err := os.Stat(file)
	if err != nil {
		return errors.New("開けません")
	}
	if info.IsDir() {
		return errors.New("フォルダです")
	}
	if info.Size() > ust8core.MaxFileBytes {
		return fmt.Errorf("大きすぎます（%dMBまで）", ust8core.MaxFileBytes/1024/1024)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("読めません: %w", err)
	}
	doc := ust8core.Read(raw)
	if doc.Lossy {
		fmt.Fprintf(stderr, "ust8: %s: 警告: 読めない文字があり、一部を「�」に置き換えました\n", file)
	}
	text := doc.Output(opts.tandokuon)
	if opts.stdout {
		_, err := io.WriteString(stdout, text)
		return err
	}

	dir := opts.outDir
	if dir == "" {
		dir = filepath.Dir(file)
	}
	target := filepath.Join(dir, ust8core.OutputFileName(file, opts.suffix))
	if err := writeFile(target, text, opts.force); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("%s がすでにあるので飛ばしました（上書きするなら --force）", target)
		}
		return fmt.Errorf("保存できません: %w", err)
	}
	if !opts.quiet {
		note := ""
		if opts.tandokuon {
			note = fmt.Sprintf("、単独音に %d 行", len(doc.Changed))
		}
		fmt.Fprintf(stderr, "%s → %s（%s → UTF-8%s）\n", file, target, doc.Encoding, note)
	}
	return nil
}

func writeFile(target, text string, force bool) error {
	flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if force {
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}
	f, err := os.OpenFile(target, flags, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(f, text); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
