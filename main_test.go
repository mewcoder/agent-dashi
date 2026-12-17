package main

import (
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestWelcomeProjectLink(t *testing.T) {
	window, err := newWelcome()
	if err != nil {
		t.Fatal(err)
	}
	view := ui.NewTester(window.view, minWidth, minHeight)
	if !view.HasText("Agent大师") || len(view.OpenedURLs()) != 0 {
		t.Fatalf("unexpected launch state: %q, URLs %q", view.Texts(), view.OpenedURLs())
	}

	view.FailOpenURL(errors.New("no browser available"))
	if err := view.Click("在 GitHub 查看进展"); err != nil {
		t.Fatal(err)
	}
	if !view.HasText("无法打开浏览器，请重试。") {
		t.Fatal("missing feedback after a failed attempt")
	}

	view.FailOpenURL(nil)
	if err := view.Click("在 GitHub 查看进展"); err != nil {
		t.Fatal(err)
	}
	const repo = "https://github.com/mewcoder/agent-dashi"
	if got := view.OpenedURLs(); !slices.Equal(got, []string{repo, repo}) {
		t.Fatalf("opened URLs after retry: %q", got)
	}
	if view.HasText("无法打开浏览器，请重试。") {
		t.Fatal("error still visible after retry")
	}
}

func TestWelcomeAppearance(t *testing.T) {
	window, err := newWelcome()
	if err != nil {
		t.Fatal(err)
	}
	view := ui.NewTester(window.view, defaultWidth, defaultHeight)
	for _, mode := range []string{"light", "dark"} {
		t.Run(mode, func(t *testing.T) {
			view.SetDark(mode == "dark")
			if !view.HasText("Agent大师") || !view.HasText("在 GitHub 查看进展") {
				t.Fatalf("missing welcome content: %q", view.Texts())
			}
			file, err := os.Create(filepath.Join(t.ArtifactDir(), mode+".png"))
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			if err := png.Encode(file, view.Image()); err != nil {
				t.Fatal(err)
			}
		})
	}
}
