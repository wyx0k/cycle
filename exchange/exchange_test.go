package exchange

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// newExchange creates a fresh Exchange for each test (avoids singleton state).
func newExchange() *Exchange { return &Exchange{} }

func TestPublishSubscribe(t *testing.T) {
	e := newExchange()
	got := make(chan any, 1)
	e.Subscribe("test", func(msg *Msg) { got <- msg.Data })

	e.Publish("test", "hello")

	select {
	case v := <-got:
		if v != "hello" {
			t.Fatalf("want hello, got %v", v)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for message")
	}
}

func TestNoSubscribers(t *testing.T) {
	e := newExchange()
	if err := e.Publish("ghost", 42); err != nil {
		t.Fatal(err)
	}
}

func TestFanOut(t *testing.T) {
	e := newExchange()
	const n = 5
	var wg sync.WaitGroup
	wg.Add(n)
	for range n {
		e.Subscribe("fanout", func(msg *Msg) { wg.Done() })
	}

	e.Publish("fanout", "broadcast")

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timeout: not all subscribers received the message")
	}
}

func TestUnsubscribe(t *testing.T) {
	e := newExchange()
	var count atomic.Int32
	sub := e.Subscribe("unsub", func(*Msg) { count.Add(1) })

	e.Publish("unsub", 1)
	time.Sleep(50 * time.Millisecond) // let handler run

	e.Unsubscribe("unsub", sub)
	e.Publish("unsub", 2) // should not reach handler
	time.Sleep(50 * time.Millisecond)

	if count.Load() != 1 {
		t.Fatalf("want 1 message received, got %d", count.Load())
	}
}

func TestConcurrentPublish(t *testing.T) {
	e := newExchange()
	const msgs = 1000
	var received atomic.Int32
	var wg sync.WaitGroup
	wg.Add(msgs)

	e.Subscribe("concurrent", func(*Msg) {
		received.Add(1)
		wg.Done()
	})

	for i := range msgs {
		go e.Publish("concurrent", i)
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatalf("timeout: only received %d/%d messages", received.Load(), msgs)
	}
}

func TestSlowConsumerLog(t *testing.T) {
	e := newExchange()
	// Block the handler so the queue builds up.
	block := make(chan struct{})
	// We publish slowConsumerThreshold messages while handler is blocked.
	e.Subscribe("slow", func(*Msg) { <-block })

	for i := range slowConsumerThreshold {
		e.Publish("slow", i)
	}

	// Give the subscriber goroutine time to pick up the first message and block.
	time.Sleep(50 * time.Millisecond)

	// Verify no panic/deadlock when threshold is hit (log emitted to stderr).
	close(block) // unblock handler

	// Drain remaining messages.
	time.Sleep(200 * time.Millisecond)
	e.Close()
}

func TestClose(t *testing.T) {
	e := newExchange()
	e.Subscribe("a", func(*Msg) {})
	e.Subscribe("b", func(*Msg) {})
	// Close must not deadlock or panic.
	done := make(chan struct{})
	go func() { e.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Close deadlocked")
	}
}
