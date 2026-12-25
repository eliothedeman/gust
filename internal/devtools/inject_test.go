package devtools

import (
	"testing"

	"github.com/eliothedeman/check"
)

func TestInjectReloadScript(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"body", "<html><body><p>hi</p></body></html>", "<html><body><p>hi</p>" + reloadTag + "</body></html>"},
		{"uppercase body", "<HTML><BODY>x</BODY></HTML>", "<HTML><BODY>x" + reloadTag + "</BODY></HTML>"},
		{"mixed case and spaced body", "<body>x</BoDy >\n</html>", "<body>x" + reloadTag + "</BoDy >\n</html>"},
		{"body tag quoted earlier", "<body><!-- </body> --><p>x</p></body>", "<body><!-- </body> --><p>x</p>" + reloadTag + "</body>"},
		{"no body", "<p>hi</p>", "<p>hi</p>\n" + reloadTag},
		{"no body, trailing newline", "<p>hi</p>\n", "<p>hi</p>\n" + reloadTag},
		{"no body, trailing space", "<p>hi</p> ", "<p>hi</p> \n" + reloadTag},
		{"empty", "", reloadTag},
	} {
		t.Run(c.name, func(t *testing.T) {
			defer recoverCheck(t)
			check.Eq(string(injectReloadScript([]byte(c.in))), c.want)
		})
	}
}

func TestInjectReloadScriptKeepsInput(t *testing.T) {
	defer recoverCheck(t)
	in := []byte("<body></body>")
	out := injectReloadScript(in)
	check.SliceEq(in, []byte("<body></body>"), "input modified")
	check.SliceEq(out, []byte("<body>"+reloadTag+"</body>"))
}
