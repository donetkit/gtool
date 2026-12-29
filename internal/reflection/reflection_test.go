// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package reflection_test

import (
	"reflect"
	"testing"

	"github.com/donetkit/gtool/internal/reflection"
)

func TestOrigin(t *testing.T) {
	s := "s"
	for _, v := range []any{&s, reflect.ValueOf(&s)} {
		typ := reflection.OriginTypeAndKind(v)
		val := reflection.OriginValueAndKind(v)
		if typ.InputKind != reflect.Pointer || typ.OriginKind != reflect.String || val.InputKind != reflect.Pointer || val.OriginKind != reflect.String {
			t.Fatal(typ, val)
		}
	}
	if got := reflection.OriginTypeAndKind(reflect.Value{}); got.OriginKind != reflect.Invalid {
		t.Fatal(got)
	}
	if got := reflection.OriginTypeAndKind((*[]int)(nil)); got.OriginKind != reflect.Slice {
		t.Fatal(got)
	}
}
