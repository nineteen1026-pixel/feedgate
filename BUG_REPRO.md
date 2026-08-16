# BUG_REPRO

## 现象

租户配额桶在多个发送协程同时投递时会超发。配额配成 4000，实际放行远超 4000
（实测一次跑出 6040 条），并且 `Used()` 的读数明显小于真实放行数，导致后续还能
继续放行，限流形同虚设。单线程顺序调用 `Allow` 时一切正常。

## 复现步骤

1. `cp _v6/bug1/zz_verify_test.go internal/limit/`
2. `GOTOOLCHAIN=local go test -race ./internal/limit -run TestVerify -count=20`
3. 测试用 200 个协程、每个协程 20 次 `Allow(1)` 打满配额 4000，随后再顺序补放，
   统计总放行条数。

## 实际输出

```
    zz_verify_test.go:46: 第 1 轮：配额上限 4000，实际总放行 6040 条（并发阶段 4000 条 + 之后补放 2040 条），超发 2040 条
--- FAIL: TestVerifyBucketQuotaUnderConcurrency (0.01s)
FAIL
FAIL	feedgate/internal/limit	0.030s
FAIL
```

## 期望行为

无论多少协程并发调用，`(*Bucket).Allow` 放行的总量都不得超过配额上限，
`Used()` 必须等于实际放行数。

## 影响范围

`internal/limit` 的 `(*Bucket).Allow`，进而影响所有走配额限流的租户：
高并发下限流失效，下游可能被打爆。
