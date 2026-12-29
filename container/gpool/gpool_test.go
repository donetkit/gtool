package gpool

import (
	"testing"
	"time"
)

func TestClosedPool(t *testing.T) {
	p := New(0, func() (any, error) { return 3, nil })
	if err := p.Put(1); err != nil {
		t.Fatal(err)
	}
	p.Close()
	p.Close()
	if _, err := p.Get(); err == nil || p.Size() != 0 || p.Put(2) == nil {
		t.Fatal("closed pool still active")
	}
}

func TestExpiration(t *testing.T) {
	var expired []any
	p := New(-time.Second, nil, func(v any) { expired = append(expired, v) })
	defer p.Close()
	if err := p.Put(1); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Get(); err == nil || len(expired) != 1 || expired[0] != 1 {
		t.Fatal(expired, err)
	}
}
