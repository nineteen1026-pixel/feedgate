# BUG_REPRO

## 现象

投递工作线程从暂存环取走一批消息后，只要生产者又往环里写入新的一批，
上一批（调用方还拿在手里、还没投递完）的内容就会被新一批悄悄覆盖。
表现为日志里同一条消息被投递两次，而先前那批消息凭空消失。

## 复现步骤

1. `cp _v6/bug2/zz_verify_test.go internal/buffer/`
2. `GOTOOLCHAIN=local go test ./internal/buffer -run TestVerify -count=20`
3. 测试先 Push 三条（first-1..3）并 `Drain()` 拿到第一批，再 Push 三条
   （second-4..6）并 `Drain()` 拿到第二批，然后回头检查第一批的内容。

## 实际输出

```
    zz_verify_test.go:31: 写入第二批后，第一批第 0 条变成了 "second-4"（ID="4"），want "first-1"；此时第一批 = [biz.order[4] biz.order[5] biz.order[6]]，第二批 = [biz.order[4] biz.order[5] biz.order[6]]
--- FAIL: TestVerifyDrainBatchesAreIndependent (0.00s)
FAIL
FAIL	feedgate/internal/buffer	0.002s
FAIL
```

## 期望行为

`(*Ring).Drain` 交出去的批次归调用方所有，后续写入不得改动它。

## 影响范围

`internal/buffer` 的 `(*Ring).Drain`，影响所有先取批次、再异步投递的调用路径：
消息内容错乱、重复投递、原始批次丢失。
