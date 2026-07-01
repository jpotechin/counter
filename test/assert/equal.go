package assert

import (
	"reflect"
	"strings"
	"testing"
)

// Equal asserts that the want value is deeply equal to the got value.
func Equal(t *testing.T, want any, got any, messages ...string) {
	t.Helper()
	if reflect.DeepEqual(want, got) {
		return
	}
	message := strings.Join(messages, " ")
	if message != "" {
		t.Log(message)
	}
	t.Logf("\nwant:\n%v\ngot:  \n%v", want, got)
	t.Fail()
}
