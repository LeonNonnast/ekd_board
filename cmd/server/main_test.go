package main

import (
	"net/http"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/auth"
)

func TestAuthDeadlineLeavesTimeToWriteResponse(t *testing.T) {
	server := newHTTPServer(":0", http.NotFoundHandler())
	if auth.RequestTimeout <= 0 || server.WriteTimeout-auth.RequestTimeout < 5*time.Second {
		t.Fatalf("auth deadline %s must leave at least 5s before server WriteTimeout %s", auth.RequestTimeout, server.WriteTimeout)
	}
}
