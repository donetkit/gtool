package gparser

import (
	"testing"
)

func TestLoad(t *testing.T) {
	p, err := LoadJson("{\"name\":\"value\"}")
	if err != nil || p.Get("name").String() != "value" {
		t.Fatal(p, err)
	}
	if _, err = LoadJson("{"); err == nil {
		t.Fatal("invalid input accepted")
	}
}
