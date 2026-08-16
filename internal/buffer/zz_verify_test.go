package buffer

import "testing"

func TestVerifyDrainBatchesAreIndependent(t *testing.T) {
    r := NewRing(3)

    r.PushAll([]Item{
        {ID: "1", Topic: "ops.alert", Body: "first-1"},
        {ID: "2", Topic: "ops.alert", Body: "first-2"},
        {ID: "3", Topic: "ops.alert", Body: "first-3"},
    })
    first := r.Drain()
    if len(first) != 3 {
        t.Fatalf("第一批 Drain() 返回 %d 条, want 3", len(first))
    }

    r.PushAll([]Item{
        {ID: "4", Topic: "biz.order", Body: "second-4"},
        {ID: "5", Topic: "biz.order", Body: "second-5"},
        {ID: "6", Topic: "biz.order", Body: "second-6"},
    })
    second := r.Drain()
    if len(second) != 3 {
        t.Fatalf("第二批 Drain() 返回 %d 条, want 3", len(second))
    }

    wantFirst := []string{"first-1", "first-2", "first-3"}
    for i, want := range wantFirst {
        if first[i].Body != want {
            t.Fatalf("写入第二批后，第一批第 %d 条变成了 %q（ID=%q），want %q；此时第一批 = %v，第二批 = %v",
                i, first[i].Body, first[i].ID, want, first, second)
        }
    }

    wantSecond := []string{"second-4", "second-5", "second-6"}
    for i, want := range wantSecond {
        if second[i].Body != want {
            t.Fatalf("第二批第 %d 条 = %q, want %q", i, second[i].Body, want)
        }
    }
}
