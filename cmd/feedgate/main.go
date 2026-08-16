// Command feedgate runs a single delivery pass of the message gateway and
// prints what happened to every incoming message.
//
// The pass wires the pipeline end to end: subscription matching, per tenant
// rate limiting, duplicate suppression, routing and preview rendering.
package main

import (
	"fmt"
	"os"
	"time"

	"feedgate/internal/buffer"
	"feedgate/internal/clock"
	"feedgate/internal/limit"
	"feedgate/internal/msgid"
	"feedgate/internal/route"
	"feedgate/internal/subscribe"
	"feedgate/internal/trim"
)

type incoming struct {
	tenant string
	topic  string
	body   string
}

var feed = []incoming{
	{"acme", "ops.alert.disk", "disk usage on node-7 crossed 92 percent"},
	{"acme", "ops.alert.disk", "disk usage on node-7 crossed 92 percent"},
	{"acme", "biz.order.paid", "order 88213 was paid, amount 1290.00 CNY"},
	{"acme", "ops.alert.cpu", "cpu steal time on node-3 above 30 percent for 5m"},
	{"acme", "misc.debug", "debug ping from the operator console"},
	{"acme", "ops.alert.net", "packet loss towards az-b is 4 percent"},
}

func main() {
	subs := subscribe.NewRegistry()
	for _, s := range []struct {
		topic string
		qos   int
	}{
		{"ops.alert", 2},
		{"biz.order", 1},
	} {
		if err := subs.Topic(s.topic, s.qos); err != nil {
			fmt.Fprintf(os.Stderr, "订阅 %s 失败: %v\n", s.topic, err)
			os.Exit(1)
		}
	}

	table := route.NewTable()
	table.Register(&route.Endpoint{Name: "pager", Addr: "pager.internal:9100"})
	table.Register(&route.Endpoint{Name: "billing", Addr: "billing.internal:9200"})
	table.SetFallback(&route.Endpoint{Name: "archive", Addr: "archive.internal:9000"})
	table.AddNamed("ops.alert.", "pager")
	table.AddNamed("biz.", "billing")

	quotas := limit.NewRegistry(3)
	dedup := msgid.NewSet(64)
	staging := buffer.NewRing(8)
	window := clock.NewWindow(clock.NewManual(time.Now()), time.Minute)

	fmt.Println("feedgate 路由表:")
	fmt.Print(table.Describe())
	fmt.Println()

	for _, in := range feed {
		sub, ok := subs.Match(in.topic)
		if !ok {
			fmt.Printf("skip     %-16s 无匹配订阅\n", in.topic)
			continue
		}

		id := msgid.New(in.tenant, in.topic, in.body)
		if dedup.Seen(id) {
			fmt.Printf("dup      %-16s id=%s\n", in.topic, msgid.Short(id))
			continue
		}

		bucket := quotas.Bucket(in.tenant)
		if !bucket.Allow(1) {
			fmt.Printf("throttle %-16s %s\n", in.topic, bucket)
			continue
		}

		if !staging.Push(buffer.Item{ID: id, Topic: in.topic, Body: in.body}) {
			fmt.Printf("drop     %-16s 缓冲已满\n", in.topic)
			continue
		}
		fmt.Printf("queue    %-16s qos=%d queue=%s\n", in.topic, sub.Effective(), sub.Queue)
	}

	fmt.Println()
	batch := staging.Drain()
	fmt.Printf("投递 %d 条，丢弃 %d 条，重复 %d 条，窗口翻滚 %v\n",
		len(batch), staging.Dropped(), dedup.Hits(), window.Rolled())

	for _, it := range batch {
		addr, ok := table.Target(it.Topic)
		if !ok {
			fmt.Printf("  ! %s 没有可用的下游\n", it.Topic)
			continue
		}
		fmt.Printf("  -> %-22s %s\n", addr, trim.Summary(it.Topic, it.Body, 28))
	}

	for _, name := range quotas.Names() {
		fmt.Printf("\n配额 %s\n", quotas.Bucket(name))
	}
}
