package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMainViewStartup(t *testing.T) {
	view := ui.NewTester(mainView, 800, 600)
	for _, mode := range []string{"light", "dark"} {
		t.Run(mode, func(t *testing.T) {
			view.SetDark(mode == "dark")
			if urls := view.OpenedURLs(); len(urls) > 0 {
				t.Fatalf("unexpected URLs opened at startup: %q", urls)
			}
			if view.FramePending() {
				t.Fatal("view did not settle after startup")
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
