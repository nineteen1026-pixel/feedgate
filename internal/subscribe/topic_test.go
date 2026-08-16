package subscribe

import (
	"errors"
	"testing"
)

func TestTopicRegisters(t *testing.T) {
	r := NewRegistry()

	if err := r.Topic("ops.alert", 1); err != nil {
		t.Fatalf("Topic 返回 %v, want nil", err)
	}
	s, ok := r.Lookup("ops.alert")
	if !ok {
		t.Fatal("Lookup 未找到刚注册的订阅")
	}
	if s.QoS != 1 {
		t.Fatalf("QoS = %d, want 1", s.QoS)
	}
	if s.Queue != "q.ops-alert" {
		t.Fatalf("Queue = %q, want %q", s.Queue, "q.ops-alert")
	}
}

func TestTopicAcceptsSupportedLevels(t *testing.T) {
	r := NewRegistry()
	for qos := 0; qos <= MaxQoS; qos++ {
		if err := r.Topic("ops.alert", qos); err != nil {
			t.Fatalf("QoS %d 被拒: %v", qos, err)
		}
	}
	if r.Len() != 1 {
		t.Fatalf("Len() = %d, want 1（同名订阅应覆盖）", r.Len())
	}
}

func TestTopicRejectsEmptyName(t *testing.T) {
	r := NewRegistry()
	if err := r.Topic("", 1); !errors.Is(err, ErrInvalidTopic) {
		t.Fatalf("空 topic 返回 %v, want ErrInvalidTopic", err)
	}
	if err := r.Topic("   ", 1); !errors.Is(err, ErrInvalidTopic) {
		t.Fatalf("空白 topic 返回 %v, want ErrInvalidTopic", err)
	}
	if r.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", r.Len())
	}
}

func TestMatchCoversSubTopics(t *testing.T) {
	r := NewRegistry()
	if err := r.Topic("ops.alert", 2); err != nil {
		t.Fatalf("Topic 返回 %v", err)
	}

	if _, ok := r.Match("ops.alert"); !ok {
		t.Fatal("精确匹配失败")
	}
	if _, ok := r.Match("ops.alert.disk"); !ok {
		t.Fatal("子主题匹配失败")
	}
	if _, ok := r.Match("ops.alerting"); ok {
		t.Fatal("ops.alerting 不应被 ops.alert 覆盖")
	}
}

func TestRemoveAndTopics(t *testing.T) {
	r := NewRegistry()
	_ = r.Topic("biz.order", 0)
	_ = r.Topic("ops.alert", 1)

	if got := r.Topics(); len(got) != 2 || got[0] != "biz.order" || got[1] != "ops.alert" {
		t.Fatalf("Topics() = %v", got)
	}
	if !r.Remove("biz.order") {
		t.Fatal("Remove 返回 false, want true")
	}
	if r.Remove("biz.order") {
		t.Fatal("重复 Remove 返回 true, want false")
	}
	if r.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", r.Len())
	}
}

func TestEffectiveClamps(t *testing.T) {
	cases := []struct {
		in   Subscription
		want int
	}{
		{Subscription{QoS: 0}, 0},
		{Subscription{QoS: 2}, 2},
	}
	for _, c := range cases {
		if got := c.in.Effective(); got != c.want {
			t.Fatalf("Effective() = %d, want %d", got, c.want)
		}
	}
}
