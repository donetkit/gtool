package gerror

import (
	"errors"
	"testing"
)

func TestWrap(t *testing.T) {
	base := errors.New("original")
	err := Wrap(base, "context")
	if !errors.Is(err, base) || Cause(err) != base || Wrap(nil, "empty") != nil {
		t.Fatal(err)
	}
}
