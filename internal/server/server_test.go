package server

import (
	"bufio"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func waitForAddr(t *testing.T, srv *Server) string {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		addr := srv.Addr()
		if addr != "" && addr != ":0" && addr != "127.0.0.1:0" {
			return addr
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("server did not bind listener in time")
	return ""
}

func TestServerEndToEndAndGracefulShutdown(t *testing.T) {
	snapshotPath := filepath.Join(t.TempDir(), "dump.json")

	cfg := Config{
		Address:          "127.0.0.1:0",
		SnapshotPath:     snapshotPath,
		AutoSaveInterval: 0,
		AutoLoad:         true,
	}

	srv := NewServerWithConfig(cfg)
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Start()
	}()

	addr := waitForAddr(t, srv)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	reader := bufio.NewReader(conn)

	send := func(cmd string) string {
		if _, err := conn.Write([]byte(cmd + "\n")); err != nil {
			t.Fatalf("write %q failed: %v", cmd, err)
		}
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read after %q failed: %v", cmd, err)
		}
		return strings.TrimSpace(line)
	}

	if got := send("PING"); got != "PONG" {
		t.Fatalf("PING = %q, want PONG", got)
	}
	if got := send("SET persistkey persistval"); got != "OK" {
		t.Fatalf("SET = %q, want OK", got)
	}
	conn.Close()

	if err := srv.Shutdown(); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
	if err := <-errCh; err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	// Restart a new server pointing at the same snapshot to verify auto-load.
	srv2 := NewServerWithConfig(cfg)
	errCh2 := make(chan error, 1)
	go func() {
		errCh2 <- srv2.Start()
	}()

	addr2 := waitForAddr(t, srv2)
	conn2, err := net.Dial("tcp", addr2)
	if err != nil {
		t.Fatalf("dial2 failed: %v", err)
	}
	defer conn2.Close()

	if _, err := conn2.Write([]byte("GET persistkey\n")); err != nil {
		t.Fatalf("write GET failed: %v", err)
	}
	line, err := bufio.NewReader(conn2).ReadString('\n')
	if err != nil {
		t.Fatalf("read GET failed: %v", err)
	}
	if got := strings.TrimSpace(line); got != "persistval" {
		t.Fatalf("GET after reload = %q, want persistval", got)
	}

	if err := srv2.Shutdown(); err != nil {
		t.Fatalf("srv2 Shutdown failed: %v", err)
	}
	if err := <-errCh2; err != nil {
		t.Fatalf("srv2 Start returned error: %v", err)
	}
}
