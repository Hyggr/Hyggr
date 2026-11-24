package store

import (
	"context"
	"testing"
)

func TestOpenRejectsEmptyURL(t *testing.T) {
	for _, url := range []string{"", "  "} {
		if s, err := Open(context.Background(), url); err == nil {
			s.Close()
			t.Fatal("Open accepted an empty database URL")
		}
	}
}

func TestOpenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if s, err := Open(ctx, "postgres://unused:unused@127.0.0.1:1/unused?sslmode=disable"); err == nil {
		s.Close()
		t.Fatal("Open accepted a cancelled startup context")
	}
}
