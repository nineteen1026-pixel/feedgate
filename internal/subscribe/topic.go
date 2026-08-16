// Package subscribe keeps track of the topics the gateway is willing to
// deliver, together with the quality of service level requested for each.
package subscribe

import (
	"errors"
	"sort"
	"strings"
	"sync"
)

// ErrInvalidTopic is returned when a subscription request is not acceptable.
var ErrInvalidTopic = errors.New("subscribe: invalid topic")

// MaxQoS is the highest quality of service level the gateway speaks.
const MaxQoS = 2

// Subscription is a registered topic together with its delivery settings.
type Subscription struct {
	Topic string
	QoS   int
	Queue string
}

// Effective returns the QoS actually used when delivering, clamped to the
// range the transport supports.
func (s Subscription) Effective() int {
	if s.QoS > MaxQoS {
		return MaxQoS
	}
	if s.QoS < 0 {
		return 0
	}
	return s.QoS
}

// Registry stores the active subscriptions of one gateway instance.
//
// The zero value is not usable, call NewRegistry instead.
type Registry struct {
	mu   sync.Mutex
	subs map[string]Subscription
}

// NewRegistry returns an empty subscription registry.
func NewRegistry() *Registry {
	return &Registry{subs: make(map[string]Subscription)}
}

// Topic registers name at the given quality of service level. Re-registering
// an existing topic replaces its settings. It returns ErrInvalidTopic when
// the request is not acceptable.
func (r *Registry) Topic(name string, qos int) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrInvalidTopic
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.subs[name] = Subscription{Topic: name, QoS: qos, Queue: queueFor(name)}
	return nil
}

// Lookup returns the subscription registered for name.
func (r *Registry) Lookup(name string) (Subscription, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.subs[name]
	return s, ok
}

// Match reports whether topic is covered by a registered subscription. A
// subscription covers every topic that starts with its own name followed by
// a dot separated segment.
func (r *Registry) Match(topic string) (Subscription, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s, ok := r.subs[topic]; ok {
		return s, true
	}
	for name, s := range r.subs {
		if strings.HasPrefix(topic, name+".") {
			return s, true
		}
	}
	return Subscription{}, false
}

// Remove drops the subscription for name and reports whether it existed.
func (r *Registry) Remove(name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.subs[name]
	delete(r.subs, name)
	return ok
}

// Topics lists the registered topic names in a stable order.
func (r *Registry) Topics() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.subs))
	for name := range r.subs {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// Len reports how many subscriptions are registered.
func (r *Registry) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.subs)
}

func queueFor(name string) string {
	return "q." + strings.ReplaceAll(name, ".", "-")
}
