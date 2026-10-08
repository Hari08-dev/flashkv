package pubsub

import (
	"bufio"
	"net"
	"strings"
	"testing"

	"github.com/Hari08-dev/flashkv/internal/client"
)

func newPipeClient(t *testing.T) (*client.Client, net.Conn) {
	t.Helper()
	serverConn, clientConn := net.Pipe()
	t.Cleanup(func() {
		serverConn.Close()
		clientConn.Close()
	})
	return client.New(serverConn), clientConn
}

func TestSubscribePublishUnsubscribe(t *testing.T) {
	ps := New()
	c1, r1 := newPipeClient(t)
	c2, r2 := newPipeClient(t)

	ps.Subscribe("news", c1)
	ps.Subscribe("news", c2)

	if got := ps.SubscriberCount("news"); got != 2 {
		t.Fatalf("SubscriberCount = %d, want 2", got)
	}

	msgCh1 := make(chan string, 1)
	msgCh2 := make(chan string, 1)

	go func() {
		line, _ := bufio.NewReader(r1).ReadString('\n')
		msgCh1 <- strings.TrimSpace(line)
	}()
	go func() {
		line, _ := bufio.NewReader(r2).ReadString('\n')
		msgCh2 <- strings.TrimSpace(line)
	}()

	delivered := ps.Publish("news", "hello")
	if delivered != 2 {
		t.Fatalf("Publish delivered = %d, want 2", delivered)
	}

	if m := <-msgCh1; m != "[news] hello" {
		t.Fatalf("c1 got %q, want %q", m, "[news] hello")
	}
	if m := <-msgCh2; m != "[news] hello" {
		t.Fatalf("c2 got %q, want %q", m, "[news] hello")
	}

	ps.Unsubscribe("news", c1)
	if got := ps.SubscriberCount("news"); got != 1 {
		t.Fatalf("SubscriberCount after Unsubscribe = %d, want 1", got)
	}

	ps.UnsubscribeAll(c2)
	if got := ps.SubscriberCount("news"); got != 0 {
		t.Fatalf("SubscriberCount after UnsubscribeAll = %d, want 0", got)
	}
}
