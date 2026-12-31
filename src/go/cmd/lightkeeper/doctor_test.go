package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"lightkeeper/internal/model"
	"lightkeeper/internal/transport"
)

func TestDoctorRejectsBadResponses(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "ps-check-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	t.Setenv("LIGHTKEEPER_HOME", dir)
	listener, err := transport.Listen(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	for _, test := range []struct {
		version, schema int
		partial         bool
		want            string
	}{
		{2, 1, false, "Incompatible service protocol"},
		{1, 2, false, "Incompatible service"},
		{1, 1, true, "discovery incomplete"},
	} {
		listener.SetDeadline(time.Now().Add(3 * time.Second))
		done := make(chan error, 1)
		go func() {
			c, err := listener.Accept()
			if err != nil {
				done <- err
				return
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(3 * time.Second))
			var req model.Request
			if err := json.NewDecoder(c).Decode(&req); err != nil || req.Op != "list" {
				done <- fmt.Errorf("expected list, got %q (%v)", req.Op, err)
				return
			}
			_, err = fmt.Fprintf(c, `{"v":%d,"id":%q,"ok":true,"result":{"source":"live","schema":%d,"partial":%t}}`+"\n",
				test.version, req.ID, test.schema, test.partial)
			done <- err
		}()
		var out bytes.Buffer
		code := doctor(context.Background(), &out)
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if code != 1 || !strings.Contains(out.String(), test.want) {
			t.Fatalf("expected %s, got exit %d, %s", test.want, code, out.String())
		}
	}
}
