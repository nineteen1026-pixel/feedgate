package route

import "testing"

func newTestTable() *Table {
	t := NewTable()
	t.Register(&Endpoint{Name: "pager", Addr: "pager.internal:9100"})
	t.Register(&Endpoint{Name: "billing", Addr: "billing.internal:9200"})
	t.SetFallback(&Endpoint{Name: "archive", Addr: "archive.internal:9000"})
	return t
}

func TestTargetDirectRule(t *testing.T) {
	tbl := newTestTable()
	tbl.Add("ops.", &Endpoint{Name: "pager", Addr: "pager.internal:9100"})

	addr, ok := tbl.Target("ops.alert.disk")
	if !ok {
		t.Fatal("Target 返回 ok = false, want true")
	}
	if addr != "pager.internal:9100" {
		t.Fatalf("Target = %q, want %q", addr, "pager.internal:9100")
	}
}

func TestTargetNamedRule(t *testing.T) {
	tbl := newTestTable()
	tbl.AddNamed("biz.", "billing")

	addr, ok := tbl.Target("biz.order.paid")
	if !ok {
		t.Fatal("Target 返回 ok = false, want true")
	}
	if addr != "billing.internal:9200" {
		t.Fatalf("Target = %q, want %q", addr, "billing.internal:9200")
	}
}

func TestTargetPrefersLongestPrefix(t *testing.T) {
	tbl := newTestTable()
	tbl.AddNamed("ops.", "billing")
	tbl.AddNamed("ops.alert.", "pager")

	addr, _ := tbl.Target("ops.alert.disk")
	if addr != "pager.internal:9100" {
		t.Fatalf("Target = %q, want pager 的地址", addr)
	}
	if rules := tbl.Rules(); rules[0].Prefix != "ops.alert." {
		t.Fatalf("规则未按前缀长度排序: %v", rules)
	}
}

func TestTargetFallback(t *testing.T) {
	tbl := newTestTable()
	tbl.AddNamed("ops.", "pager")

	addr, ok := tbl.Target("misc.hello")
	if !ok || addr != "archive.internal:9000" {
		t.Fatalf("Target = %q, %v, want 兜底地址", addr, ok)
	}
}

func TestTargetWithoutFallback(t *testing.T) {
	tbl := NewTable()
	if addr, ok := tbl.Target("misc.hello"); ok || addr != "" {
		t.Fatalf("Target = %q, %v, want \"\", false", addr, ok)
	}
}

func TestEndpointLookup(t *testing.T) {
	tbl := newTestTable()
	if _, ok := tbl.Endpoint("pager"); !ok {
		t.Fatal("Endpoint(\"pager\") 未找到")
	}
	if _, ok := tbl.Endpoint("nope"); ok {
		t.Fatal("Endpoint(\"nope\") 不应存在")
	}
}

func TestDescribe(t *testing.T) {
	tbl := newTestTable()
	tbl.AddNamed("ops.", "pager")

	want := "ops. -> pager\n* -> archive\n"
	if got := tbl.Describe(); got != want {
		t.Fatalf("Describe() = %q, want %q", got, want)
	}
}
