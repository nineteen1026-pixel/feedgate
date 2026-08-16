package buffer

import "testing"

func item(id, topic string) Item {
	return Item{ID: id, Topic: topic, Body: "body-" + id}
}

func TestRingPushAndDrain(t *testing.T) {
	r := NewRing(4)

	if !r.Push(item("1", "ops.alert")) {
		t.Fatal("Push 返回 false, want true")
	}
	if !r.Push(item("2", "ops.alert")) {
		t.Fatal("Push 返回 false, want true")
	}
	if got := r.Len(); got != 2 {
		t.Fatalf("Len() = %d, want 2", got)
	}

	batch := r.Drain()
	if len(batch) != 2 {
		t.Fatalf("Drain() 返回 %d 条, want 2", len(batch))
	}
	if batch[0].ID != "1" || batch[1].ID != "2" {
		t.Fatalf("Drain() 顺序错误: %v", batch)
	}
	if got := r.Len(); got != 0 {
		t.Fatalf("Drain 之后 Len() = %d, want 0", got)
	}
}

func TestRingDrainEmpty(t *testing.T) {
	r := NewRing(2)
	if batch := r.Drain(); batch != nil {
		t.Fatalf("空缓冲 Drain() = %v, want nil", batch)
	}
}

func TestRingDropsWhenFull(t *testing.T) {
	r := NewRing(2)

	accepted := r.PushAll([]Item{item("1", "a"), item("2", "a"), item("3", "a")})
	if accepted != 2 {
		t.Fatalf("PushAll 接收了 %d 条, want 2", accepted)
	}
	if got := r.Dropped(); got != 1 {
		t.Fatalf("Dropped() = %d, want 1", got)
	}
	if got := r.Total(); got != 2 {
		t.Fatalf("Total() = %d, want 2", got)
	}
}

func TestRingRefillsAfterDrain(t *testing.T) {
	r := NewRing(2)
	r.PushAll([]Item{item("1", "a"), item("2", "a")})
	if n := len(r.Drain()); n != 2 {
		t.Fatalf("第一批 %d 条, want 2", n)
	}

	if !r.Push(item("3", "b")) {
		t.Fatal("Drain 之后 Push 返回 false, 缓冲应已清空")
	}
	second := r.Drain()
	if len(second) != 1 || second[0].ID != "3" {
		t.Fatalf("第二批 = %v", second)
	}
}

func TestRingTopics(t *testing.T) {
	r := NewRing(4)
	r.PushAll([]Item{item("1", "ops.alert"), item("2", "biz.order"), item("3", "ops.alert")})

	topics := r.Topics()
	if len(topics) != 2 || topics[0] != "ops.alert" || topics[1] != "biz.order" {
		t.Fatalf("Topics() = %v", topics)
	}
}

func TestItemString(t *testing.T) {
	if got, want := item("7", "ops.alert").String(), "ops.alert[7]"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}
