package exchange

import (
	"sync"

	"github.com/wyx0k/fkit"
	"github.com/wyx0k/fkit/log"
)

const slowConsumerThreshold = 2000

// Msg is the message routed through the exchange.
type Msg struct {
	Topic string
	Data  any
}

// Subscriber receives messages from a topic via a dedicated goroutine.
// It uses an unbounded queue so slow consumers never lose messages.
type Subscriber struct {
	mu      sync.Mutex
	cond    *sync.Cond
	queue   []*Msg
	handler func(*Msg)
	done    chan struct{}
	closed  bool
	topic   string
}

func newSubscriber(topic string, handler func(*Msg)) *Subscriber {
	s := &Subscriber{
		handler: handler,
		done:    make(chan struct{}),
		topic:   topic,
	}
	s.cond = sync.NewCond(&s.mu)
	go s.run()
	return s
}

func (s *Subscriber) run() {
	defer close(s.done)
	for {
		s.mu.Lock()
		for len(s.queue) == 0 && !s.closed {
			s.cond.Wait()
		}
		if len(s.queue) == 0 {
			s.mu.Unlock()
			return
		}
		// Grab the whole batch to minimise lock contention.
		msgs := s.queue
		s.queue = nil
		s.mu.Unlock()
		for _, msg := range msgs {
			s.handler(msg)
		}
	}
}

func (s *Subscriber) send(msg *Msg) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.queue = append(s.queue, msg)
	qlen := len(s.queue)
	s.mu.Unlock()
	if qlen >= slowConsumerThreshold {
		log.Warnf("[exchange] slow consumer on topic %q: queue depth reached %d", s.topic, qlen)
	}
	s.cond.Signal()
}

func (s *Subscriber) close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.mu.Unlock()
	s.cond.Signal()
	<-s.done
}

// Topic manages a set of subscribers and fans out published messages.
type Topic struct {
	name string
	mu   sync.RWMutex
	subs []*Subscriber
}

func (t *Topic) subscribe(handler func(*Msg)) *Subscriber {
	s := newSubscriber(t.name, handler)
	t.mu.Lock()
	t.subs = append(t.subs, s)
	t.mu.Unlock()
	return s
}

func (t *Topic) unsubscribe(s *Subscriber) {
	t.mu.Lock()
	for i, sub := range t.subs {
		if sub == s {
			t.subs = append(t.subs[:i], t.subs[i+1:]...)
			break
		}
	}
	t.mu.Unlock()
	s.close()
}

func (t *Topic) publish(msg *Msg) {
	t.mu.RLock()
	subs := t.subs
	t.mu.RUnlock()
	for _, s := range subs {
		s.send(msg)
	}
}

func (t *Topic) closeAll() {
	t.mu.Lock()
	subs := t.subs
	t.subs = nil
	t.mu.Unlock()
	for _, s := range subs {
		s.close()
	}
}

// Exchange is the central message bus. Use Exchange() to access the singleton.
type Exchange struct {
	topics sync.Map // string -> *Topic
}

// Exchange returns the global singleton exchange.
var GetExchange = sync.OnceValue(func() *Exchange {
	return &Exchange{}
})

func (e *Exchange) getOrCreate(name string) *Topic {
	if v, ok := e.topics.Load(name); ok {
		return v.(*Topic)
	}
	t := &Topic{name: name}
	actual, _ := e.topics.LoadOrStore(name, t)
	return actual.(*Topic)
}

// Publish sends data to all subscribers of the given topic.
// If no subscribers exist the message is silently dropped.
func (e *Exchange) Publish(topic string, data any) error {
	v, ok := e.topics.Load(topic)
	if !ok {
		return nil
	}
	v.(*Topic).publish(&Msg{Topic: topic, Data: data})
	return nil
}

// Subscribe registers handler on topic and returns the Subscriber.
// Multiple subscribers on the same topic each receive every message (fan-out).
func (e *Exchange) Subscribe(topic string, handler func(*Msg)) *Subscriber {
	return e.getOrCreate(topic).subscribe(handler)
}

// Unsubscribe removes a subscriber from a topic and stops its goroutine.
func (e *Exchange) Unsubscribe(topic string, s *Subscriber) {
	if v, ok := e.topics.Load(topic); ok {
		v.(*Topic).unsubscribe(s)
	}
}

// Close drains and stops all subscribers across all topics.
func (e *Exchange) Close() {
	e.topics.Range(func(_, v any) bool {
		v.(*Topic).closeAll()
		return true
	})
}

// Init returns an fkit InitHook that initialises the exchange and closes it on shutdown.
func Init[T any](ctx *fkit.FkitContext[T]) (fkit.CloseHook[T], error) {
	_ = GetExchange()
	return func(_ *fkit.FkitContext[T], _ int) error {
		GetExchange().Close()
		return nil
	}, nil
}
