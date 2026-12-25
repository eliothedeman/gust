package devtools

import "bytes"

// reloadTag loads the dev server's client. It is injected into index pages.
const reloadTag = `<script src="/__gust/reload.js"></script>`

// injectReloadScript returns html with the reload client's script tag right
// before the closing body tag. Pages without one get it appended.
func injectReloadScript(html []byte) []byte {
	out := make([]byte, 0, len(html)+len(reloadTag)+1)
	i := lastIndexFold(html, []byte("</body"))
	if i < 0 {
		out = append(out, html...)
		if len(html) > 0 && html[len(html)-1] != '\n' {
			out = append(out, '\n')
		}
		return append(out, reloadTag...)
	}
	out = append(out, html[:i]...)
	out = append(out, reloadTag...)
	return append(out, html[i:]...)
}

// lastIndexFold returns the start of the last case-insensitive match of sep
// in b, or -1.
func lastIndexFold(b, sep []byte) int {
	for i := len(b) - len(sep); i >= 0; i-- {
		if bytes.EqualFold(b[i:i+len(sep)], sep) {
			return i
		}
	}
	return -1
}
