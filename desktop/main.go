// ust8 のデスクトップアプリ。画面は frontend/dist の HTML / CSS / JavaScript をそのまま読み込む。
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := &App{}
	err := wails.Run(&options.App{
		Title:     "ust8",
		Width:     1040,
		Height:    700,
		MinWidth:  760,
		MinHeight: 520,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		// 画面の背景（--fb-surface-page）に合わせ、読み込み中に白く光らないようにする
		BackgroundColour: &options.RGBA{R: 237, G: 233, B: 228, A: 255},
		OnStartup:        app.startup,
		Bind:             []any{app},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
		},
		Mac: &mac.Options{
			About: &mac.AboutInfo{
				Title:   "ust8",
				Message: "UST ファイルを UTF-8 に変換します",
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
