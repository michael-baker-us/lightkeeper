package transport

import "testing"

func TestFrames(t *testing.T) {
	for _, bad := range []string{`{"v":1,"v":1,"op":"list","id":"x"}`, `{"v":1,"op":"stop","target":"a","ifRevision":3,"force":true,"id":"1"}`, `{"v":2,"op":"list","id":"x"}`, `{"v":1,"op":"list","id":null}`} {
		if _, e := decode([]byte(bad)); e == nil {
			t.Fatal(bad)
		}
	}
}
