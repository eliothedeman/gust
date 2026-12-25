package devtools

import (
	"bytes"
	_ "embed"
	"html/template"
	"os"
	"path/filepath"
	"strings"
)

//go:embed shell/index.html
var shellIndexHTML string

//go:embed shell/boot.js
var shellBootJS []byte

var shellTemplate = template.Must(template.New("index.html").Parse(shellIndexHTML))

// Shell configures the page shell gust generates for an app directory that
// does not provide an index.html or boot.js of its own.
type Shell struct {
	// Title is the page title. Empty means the app directory's base name.
	Title string
	// Mount is the id selector of the element the Go app mounts into, such as
	// "#app". Empty means "#app"; a leading "#" is optional.
	Mount string
}

// shellPage is the template's data. Mount is the element id, without the
// leading "#" of the selector.
type shellPage struct {
	Title    string
	Mount    string
	StyleCSS bool
	Favicon  bool
}

// indexHTML renders the default index page for appDir. style.css and
// favicon.svg are linked only when the app directory has them.
func (s Shell) indexHTML(appDir string) []byte {
	data := shellPage{
		Title:    s.Title,
		Mount:    shellID(s.Mount),
		StyleCSS: fileExists(filepath.Join(appDir, "style.css")),
		Favicon:  fileExists(filepath.Join(appDir, "favicon.svg")),
	}
	if data.Title == "" {
		data.Title = filepath.Base(appDir)
	}
	var buf bytes.Buffer
	if err := shellTemplate.Execute(&buf, data); err != nil {
		panic("devtools: rendering the generated index.html: " + err.Error())
	}
	return buf.Bytes()
}

// defaultBoot returns the boot script for the generated shell.
func defaultBoot() []byte {
	return shellBootJS
}

// shellID turns a mount selector such as "#app" into an element id.
func shellID(mount string) string {
	id := strings.TrimPrefix(mount, "#")
	if id == "" {
		return "app"
	}
	return id
}

// fileExists reports whether path names a regular file.
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
