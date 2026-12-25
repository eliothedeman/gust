package gust

import "testing"

func TestSignalGetSet(t *testing.T) {
	s := NewSignal("a")
	if s.Get() != "a" {
		t.Fatalf("Get() = %q, want %q", s.Get(), "a")
	}
	s.Set("b")
	if s.Get() != "b" {
		t.Fatalf("Get() after Set = %q, want %q", s.Get(), "b")
	}
}

func TestSignalUpdateReplacesCurrentValue(t *testing.T) {
	s := NewSignal(2)
	s.Update(func(v int) int { return v * v })
	s.Update(func(v int) int { return v + 1 })
	if got := s.Get(); got != 5 {
		t.Fatalf("Get() after Update = %d, want 5", got)
	}
}

func TestSignalHoldsUncomparableValues(t *testing.T) {
	s := NewSignal([]int(nil))
	s.Set([]int{1})
	s.Update(func(v []int) []int { return append(v, 2) })
	if got := s.Get(); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("Get() = %v, want [1 2]", got)
	}
}

func TestSignalSetNotifiesRoot(t *testing.T) {
	notify := invalidateRoot
	t.Cleanup(func() { invalidateRoot = notify })
	notifications := 0
	invalidateRoot = func() { notifications++ }

	s := NewSignal(1)
	s.Set(1) // an unchanged value still notifies
	s.Set(2)
	s.Update(func(v int) int { return v })
	if notifications != 3 {
		t.Fatalf("root notified %d times, want 3", notifications)
	}
}
