package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	projectURL    = "https://github.com/mewcoder/agent-dashi"
	defaultWidth  = 640
	defaultHeight = 380
	minWidth      = 540
	minHeight     = 320
)

//go:embed resources/icon.png
var iconPNG []byte

type welcome struct {
	icon       *ui.Bitmap
	version    string
	openFailed bool
}

func newWelcome() (*welcome, error) {
	icon, err := ui.DecodeBitmapScaled(iconPNG, 512)
	if err != nil {
		return nil, err
	}
	return &welcome{icon: icon, version: mygo.App.Version()}, nil
}

func (w *welcome) view(c *ui.Context) {
	accent, tint := ui.Hex("#007A68"), ui.Hex("#DCF8F1")
	if c.Theme().Dark {
		accent, tint = ui.Hex("#66E1CB"), ui.Hex("#123B39")
	}
	theme := c.Theme().WithAccent(accent)
	c.SetTheme(theme)

	ui.Column(c).Fill().Gradient(tint, theme.Background, 105).Children(func() {
		bar := c.TitleBar()
		ui.Row(c).Height(max(44, bar.Height)).Padding(0, bar.Right+20, 0, bar.Left).
			AlignItems(ui.Center).DragWindow().Children(func() {
			ui.Box(c).Grow(1)
			ui.Text(c, "开发预览  "+w.version).FontSize(12).TextColor(theme.TextMuted)
		})
		ui.Row(c).Grow(1).Center().Gap(40).Padding(0, 24, 44, 24).Children(func() {
			ui.Image(c, w.icon).Size(208, 208)
			ui.Column(c).AlignItems(ui.Start).Gap(10).Children(func() {
				ui.Text(c, "Agent大师").FontSize(36).Bold()
				ui.Text(c, "AI 时代的 Agent 管家").FontSize(17).TextColor(theme.TextMuted)
				if ui.PrimaryButton(c, "在 GitHub 查看进展").MarginTop(16).Padding(10, 18).Radius(10).Clicked() {
					c.OpenURLThen(projectURL, func(err error) {
						w.openFailed = err != nil
					})
				}
				if w.openFailed {
					ui.Text(c, "无法打开浏览器，请重试。").TextColor(theme.Danger)
				}
			})
		})
	})
}

func main() {
	window, err := newWelcome()
	if err != nil {
		log.Fatal(err)
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:         "Agent大师",
			TitleBarStyle: mygo.TitleBarHiddenInset,
			Width:         defaultWidth,
			Height:        defaultHeight,
			MinWidth:      minWidth,
			MinHeight:     minHeight,
			StateKey:      "main",
			Content:       ui.View(window.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
