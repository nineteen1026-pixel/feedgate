package limit

import "testing"

func TestBucketAllowWithinQuota(t *testing.T) {
	b := NewBucket("ops", 5)

	for i := 0; i < 5; i++ {
		if !b.Allow(1) {
			t.Fatalf("第 %d 次放行被拒，配额还有 %d", i+1, b.Remaining())
		}
	}
	if got := b.Used(); got != 5 {
		t.Fatalf("Used() = %d, want 5", got)
	}
	if got := b.Remaining(); got != 0 {
		t.Fatalf("Remaining() = %d, want 0", got)
	}
}

func TestBucketRejectsOverflow(t *testing.T) {
	b := NewBucket("ops", 3)

	if !b.Allow(2) {
		t.Fatal("Allow(2) = false, want true")
	}
	if b.Allow(2) {
		t.Fatal("Allow(2) = true, 剩余配额只有 1")
	}
	if got := b.Used(); got != 2 {
		t.Fatalf("Used() = %d, want 2", got)
	}
	if got := b.Denied(); got != 1 {
		t.Fatalf("Denied() = %d, want 1", got)
	}
}

func TestBucketReset(t *testing.T) {
	b := NewBucket("ops", 2)
	b.Allow(2)
	b.Allow(1)

	b.Reset()
	if got := b.Used(); got != 0 {
		t.Fatalf("Reset 之后 Used() = %d, want 0", got)
	}
	if got := b.Denied(); got != 0 {
		t.Fatalf("Reset 之后 Denied() = %d, want 0", got)
	}
	if !b.Allow(2) {
		t.Fatal("Reset 之后 Allow(2) = false, want true")
	}
}

func TestBucketNonPositiveCharge(t *testing.T) {
	b := NewBucket("ops", 4)
	if b.Allow(0) {
		t.Fatal("Allow(0) = true, want false")
	}
	if b.Allow(-3) {
		t.Fatal("Allow(-3) = true, want false")
	}
	if got := b.Used(); got != 0 {
		t.Fatalf("Used() = %d, want 0", got)
	}
}

func TestBucketString(t *testing.T) {
	b := NewBucket("ops", 4)
	b.Allow(1)
	if got, want := b.String(), "ops 1/4"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestRegistryReusesBucket(t *testing.T) {
	r := NewRegistry(2)

	first := r.Bucket("tenant-a")
	first.Allow(1)
	again := r.Bucket("tenant-a")
	if again.Used() != 1 {
		t.Fatalf("同名租户拿到了新桶，Used() = %d", again.Used())
	}
	r.Bucket("tenant-b")

	names := r.Names()
	if len(names) != 2 || names[0] != "tenant-a" || names[1] != "tenant-b" {
		t.Fatalf("Names() = %v", names)
	}
}
