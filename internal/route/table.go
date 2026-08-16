// Package route resolves a topic name to the downstream endpoint that should
// receive the message.
//
// A Table holds an ordered list of prefix rules plus an optional fallback
// endpoint. Rules are kept sorted by descending prefix length so that the
// most specific rule wins.
package route

import (
	"sort"
	"strings"
)

// Endpoint is a downstream delivery target.
type Endpoint struct {
	Name string
	Addr string
}

// Rule binds a topic prefix to an endpoint.
type Rule struct {
	Prefix string
	Dest   *Endpoint
}

// Table is the routing table of the gateway.
//
// The zero value is not usable, call NewTable instead.
type Table struct {
	endpoints map[string]*Endpoint
	rules     []Rule
	fallback  *Endpoint
}

// NewTable returns an empty routing table.
func NewTable() *Table {
	return &Table{endpoints: make(map[string]*Endpoint)}
}

// Register makes ep addressable by name for AddNamed.
func (t *Table) Register(ep *Endpoint) {
	if ep == nil || ep.Name == "" {
		return
	}
	t.endpoints[ep.Name] = ep
}

// Endpoint returns the endpoint registered under name.
func (t *Table) Endpoint(name string) (*Endpoint, bool) {
	ep, ok := t.endpoints[name]
	return ep, ok
}

// SetFallback installs the endpoint used when no rule matches.
func (t *Table) SetFallback(ep *Endpoint) {
	t.fallback = ep
}

// Add binds prefix to ep directly, without touching the name registry.
func (t *Table) Add(prefix string, ep *Endpoint) {
	t.insert(Rule{Prefix: prefix, Dest: ep})
}

// AddNamed binds prefix to the endpoint previously registered under name.
func (t *Table) AddNamed(prefix, name string) {
	t.insert(Rule{Prefix: prefix, Dest: t.endpoints[name]})
}

func (t *Table) insert(r Rule) {
	t.rules = append(t.rules, r)
	sort.SliceStable(t.rules, func(i, j int) bool {
		return len(t.rules[i].Prefix) > len(t.rules[j].Prefix)
	})
}

// Rules returns a copy of the configured rules, most specific first.
func (t *Table) Rules() []Rule {
	out := make([]Rule, len(t.rules))
	copy(out, t.rules)
	return out
}

// Target resolves topic to the address of the endpoint that should receive
// it. It reports false when neither a rule nor a fallback applies.
func (t *Table) Target(topic string) (string, bool) {
	for i := range t.rules {
		r := t.rules[i]
		if !strings.HasPrefix(topic, r.Prefix) {
			continue
		}
		return r.Dest.Addr, true
	}
	if t.fallback == nil {
		return "", false
	}
	return t.fallback.Addr, true
}

// Describe renders the table for the startup banner.
func (t *Table) Describe() string {
	var sb strings.Builder
	for _, r := range t.rules {
		sb.WriteString(r.Prefix)
		sb.WriteString(" -> ")
		if r.Dest == nil {
			sb.WriteString("(unset)")
		} else {
			sb.WriteString(r.Dest.Name)
		}
		sb.WriteString("\n")
	}
	if t.fallback != nil {
		sb.WriteString("* -> ")
		sb.WriteString(t.fallback.Name)
		sb.WriteString("\n")
	}
	return sb.String()
}
