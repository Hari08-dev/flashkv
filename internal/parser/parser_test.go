package parser

import (
	"bufio"
	"net"
	"strings"
	"testing"

	"github.com/Hari08-dev/flashkv/internal/client"
	"github.com/Hari08-dev/flashkv/internal/datastore"
)

func execCmd(t *testing.T, p *Parser, c *client.Client, reader *bufio.Reader, cmd string) string {
	t.Helper()
	done := make(chan string, 1)
	go func() {
		line, _ := reader.ReadString('\n')
		done <- strings.TrimSpace(line)
	}()
	p.Execute(c, cmd)
	return <-done
}

func TestParserCommands(t *testing.T) {
	store := datastore.NewStore()
	p := New(store)

	sConn, cConn := net.Pipe()
	defer sConn.Close()
	defer cConn.Close()

	cl := client.New(sConn)
	reader := bufio.NewReader(cConn)

	if got := execCmd(t, p, cl, reader, "PING"); got != "PONG" {
		t.Fatalf("PING = %q, want PONG", got)
	}

	if got := execCmd(t, p, cl, reader, "SET a 123"); got != "OK" {
		t.Fatalf("SET = %q, want OK", got)
	}
	if got := execCmd(t, p, cl, reader, "GET a"); got != "123" {
		t.Fatalf("GET = %q, want 123", got)
	}

	// Non-mutating reads on missing keys
	if got := execCmd(t, p, cl, reader, "LLEN nol"); got != "0" {
		t.Fatalf("LLEN missing = %q, want 0", got)
	}
	if got := execCmd(t, p, cl, reader, "HLEN noh"); got != "0" {
		t.Fatalf("HLEN missing = %q, want 0", got)
	}
	if got := execCmd(t, p, cl, reader, "SCARD nos"); got != "0" {
		t.Fatalf("SCARD missing = %q, want 0", got)
	}
	if got := execCmd(t, p, cl, reader, "ZCARD noz"); got != "0" {
		t.Fatalf("ZCARD missing = %q, want 0", got)
	}

	// ZSet commands
	if got := execCmd(t, p, cl, reader, "ZADD lb 10 alice"); got != "1" {
		t.Fatalf("ZADD = %q, want 1", got)
	}
	if got := execCmd(t, p, cl, reader, "ZSCORE lb alice"); got != "10" {
		t.Fatalf("ZSCORE = %q, want 10", got)
	}
	if got := execCmd(t, p, cl, reader, "ZCARD lb"); got != "1" {
		t.Fatalf("ZCARD = %q, want 1", got)
	}
	if got := execCmd(t, p, cl, reader, "ZREM lb alice"); got != "1" {
		t.Fatalf("ZREM = %q, want 1", got)
	}

	// Pub/Sub subscribe & unsubscribe
	if got := execCmd(t, p, cl, reader, "SUBSCRIBE ch"); got != "Subscribed to ch" {
		t.Fatalf("SUBSCRIBE = %q", got)
	}
	if got := execCmd(t, p, cl, reader, "UNSUBSCRIBE ch"); got != "Unsubscribed from ch" {
		t.Fatalf("UNSUBSCRIBE = %q", got)
	}
}
