package utils

import (
	"reflect"
	"strings"
	"testing"
)

type Assertions struct{}

// Test returns the assertions used by golem's tests.
func Test() Assertions { return Assertions{} }

func (Assertions) Equals(t testing.TB, expected, actual any) {
	t.Helper()
	if !reflect.DeepEqual(expected, actual) {
		t.Errorf("expected %#v, got %#v", expected, actual)
	}
}

func (Assertions) Nil(t testing.TB, value any) {
	t.Helper()
	if value == nil {
		return
	}
	switch v := reflect.ValueOf(value); v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		if v.IsNil() {
			return
		}
	}
	t.Errorf("expected nil, got %#v", value)
}

func (Assertions) Contains(t testing.TB, text, part string) {
	t.Helper()
	if !strings.Contains(text, part) {
		t.Errorf("expected %q to contain %q", text, part)
	}
}
