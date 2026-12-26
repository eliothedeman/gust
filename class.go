package gust

import (
	"slices"
	"strconv"
	"strings"
	"sync"
)

// classRegistryState holds class declarations registered during package
// initialization. The mutex protects the registry if registration is called
// from multiple goroutines.
type classRegistryState struct {
	sync.Mutex
	definitions map[string]string
	sealed      bool
}

var classRegistry = classRegistryState{definitions: make(map[string]string)}

// RegisterClass registers a named class rule for installation at Mount. It is
// intended for package init functions and must be called before Mount or
// MountProgram. The style may be a CSSStyle or a raw declaration string.
//
// Names are single ASCII identifiers starting with a letter or underscore and
// containing only letters, digits, hyphens, and underscores. RegisterClass
// panics for an invalid or empty name, empty declarations, a duplicate name,
// or registration after mounting. Rules are installed in sorted name order in
// a style element marked data-gust-classes.
func RegisterClass[T StyleValue](name string, style T) {
	if !validClassName(name) {
		panic("gust: RegisterClass: invalid class name " + strconv.Quote(name))
	}
	declarations := styleText(style)
	if strings.TrimSpace(declarations) == "" {
		panic("gust: RegisterClass: class " + strconv.Quote(name) + " has no declarations")
	}

	classRegistry.Lock()
	defer classRegistry.Unlock()
	if classRegistry.sealed {
		panic("gust: RegisterClass: classes must be registered before Mount")
	}
	if _, exists := classRegistry.definitions[name]; exists {
		panic("gust: RegisterClass: duplicate class " + strconv.Quote(name))
	}
	classRegistry.definitions[name] = declarations
}

func validClassName(name string) bool {
	if name == "" || !isClassNameStart(name[0]) {
		return false
	}
	for i := 1; i < len(name); i++ {
		if !isClassNamePart(name[i]) {
			return false
		}
	}
	return true
}

func isClassNameStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isClassNamePart(c byte) bool {
	return isClassNameStart(c) || c == '-' || c >= '0' && c <= '9'
}

// registeredClassCSS returns the current rules without sealing the registry.
// It is used by native tests; the browser installer uses sealRegisteredClasses.
func registeredClassCSS() string {
	classRegistry.Lock()
	defer classRegistry.Unlock()
	return classCSSLocked()
}

// sealRegisteredClasses prevents late registrations and returns the exact CSS
// that the mount hook installs.
func sealRegisteredClasses() string {
	classRegistry.Lock()
	defer classRegistry.Unlock()
	classRegistry.sealed = true
	return classCSSLocked()
}

func classCSSLocked() string {
	names := make([]string, 0, len(classRegistry.definitions))
	for name := range classRegistry.definitions {
		names = append(names, name)
	}
	slices.Sort(names)

	var b strings.Builder
	for _, name := range names {
		b.WriteByte('.')
		b.WriteString(name)
		b.WriteByte('{')
		b.WriteString(classRegistry.definitions[name])
		b.WriteByte('}')
		b.WriteByte('\n')
	}
	return b.String()
}
