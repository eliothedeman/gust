package gust

import (
	"strings"
	"testing"
)

func resetClassRegistryForTest() {
	classRegistry.Lock()
	classRegistry.definitions = make(map[string]string)
	classRegistry.sealed = false
	classRegistry.Unlock()
}

func TestRegisterClassGeneratesSortedCSS(t *testing.T) {
	resetClassRegistryForTest()
	t.Cleanup(resetClassRegistryForTest)
	RegisterClass("z-last", CSSStyle{Color: "red", Display: "block"})
	RegisterClass("a-first", "margin:0;")
	RegisterClass("under_score2", CSSStyle{Padding: Px(8)})

	want := ".a-first{margin:0;}\n" +
		".under_score2{padding:8px;}\n" +
		".z-last{display:block;color:red;}\n"
	if got := registeredClassCSS(); got != want {
		t.Fatalf("registeredClassCSS() = %q, want %q", got, want)
	}
}

func TestRegisterClassRejectsInvalidNames(t *testing.T) {
	for _, name := range []string{"", "1leading", "-leading", "has space", "has.dot", "é"} {
		t.Run(name, func(t *testing.T) {
			resetClassRegistryForTest()
			t.Cleanup(resetClassRegistryForTest)
			got := recoverText(func() { RegisterClass(name, CSSStyle{Color: "red"}) })
			if !strings.Contains(got, "invalid class name") {
				t.Fatalf("RegisterClass(%q) panic = %q, want invalid class name", name, got)
			}
		})
	}
}

func TestRegisterClassRejectsEmptyDeclarations(t *testing.T) {
	resetClassRegistryForTest()
	t.Cleanup(resetClassRegistryForTest)
	for _, register := range []func(){
		func() { RegisterClass("empty-typed", CSSStyle{}) },
		func() { RegisterClass("empty-raw", "  \n") },
	} {
		got := recoverText(register)
		if !strings.Contains(got, "has no declarations") {
			t.Errorf("empty registration panic = %q, want no declarations error", got)
		}
	}
}

func TestRegisterClassRejectsDuplicates(t *testing.T) {
	resetClassRegistryForTest()
	t.Cleanup(resetClassRegistryForTest)
	RegisterClass("duplicate", "color:red;")
	got := recoverText(func() { RegisterClass("duplicate", CSSStyle{Color: "blue"}) })
	if !strings.Contains(got, "duplicate class") {
		t.Fatalf("duplicate registration panic = %q, want duplicate class error", got)
	}
}

func TestRegisterClassRejectsRegistrationAfterMountSeal(t *testing.T) {
	resetClassRegistryForTest()
	t.Cleanup(resetClassRegistryForTest)
	RegisterClass("before-mount", CSSStyle{Display: "block"})
	if got := sealRegisteredClasses(); got != ".before-mount{display:block;}\n" {
		t.Fatalf("sealed CSS = %q, want registered rule", got)
	}
	got := recoverText(func() { RegisterClass("after-mount", "color:red;") })
	if !strings.Contains(got, "before Mount") {
		t.Fatalf("late registration panic = %q, want before Mount error", got)
	}
}

func TestEmptyClassRegistryGeneratesNoCSS(t *testing.T) {
	resetClassRegistryForTest()
	t.Cleanup(resetClassRegistryForTest)
	if got := registeredClassCSS(); got != "" {
		t.Fatalf("empty registry CSS = %q, want empty", got)
	}
}
