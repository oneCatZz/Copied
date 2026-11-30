package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

// openFile opens a file of the chosen clip in the app the system opens it
// with, as a double click in the file manager would. It says so in the
// preview when the file is gone or the system cannot open it.
func (a *app) openFile(p *clipPreview, path string) {
	if path == "" {
		return
	}
	p.openFailed = ""
	name := filepath.Base(path)
	if _, err := os.Stat(path); err != nil {
		log.Print("opening a file: ", err)
		p.openFailed = name
		return
	}
	// The system may take a moment to start the app; the panel goes on.
	gen, id, panel := p.gen, p.id, a.panel
	go func() {
		err := mygo.Shell.OpenPath(path)
		if err == nil {
			return
		}
		log.Print("opening a file: ", err)
		if panel == nil {
			return
		}
		panel.Update(func() {
			if a.preview.gen == gen && a.preview.id == id {
				a.preview.openFailed = name
			}
		})
	}()
}
