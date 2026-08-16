# feedgate

feedgate 是一个轻量的消息投递网关。它把上游产生的事件按订阅关系筛出来，
做限流和去重，再按主题前缀路由到下游端点，最后把可读的预览摘要写进投递日志。

整个网关没有外部依赖，只用标准库，可以直接嵌进已有服务，也可以作为独立进程跑。

## 特性

- **订阅注册**：按主题名注册订阅，支持 `ops.alert` 覆盖 `ops.alert.disk` 这样的子主题匹配。
- **配额限流**：每个租户一个固定窗口计数器，超出配额的消息整条拒绝，不做部分放行。
- **重复抑制**：按 `(租户, 主题, 正文)` 派生稳定 ID，有界集合记住最近见过的 ID 并淘汰最旧的。
- **有界缓冲**：投递前先进有界暂存区，满了就计入丢弃，投递工作线程按批取走。
- **前缀路由**：路由表按前缀长度排序，最具体的规则优先，可配置兜底端点。
- **预览摘要**：把多行正文压成一行并截断到指定长度，中英文混排都按字符计算。

## 目录结构

```
cmd/feedgate/        可运行的单趟投递示例
internal/subscribe/  订阅注册表
internal/limit/      租户配额桶
internal/msgid/      消息 ID 派生与去重集合
internal/buffer/     有界暂存环
internal/route/      前缀路由表
internal/trim/       预览摘要
internal/clock/      可注入的时间源与窗口
```

## 快速开始

```bash
go run ./cmd/feedgate
```

输出大致长这样：

```
feedgate 路由表:
ops.alert. -> pager
biz. -> billing
* -> archive

queue    ops.alert.disk   qos=2 queue=q.ops-alert
dup      ops.alert.disk   id=1f09c1d6
queue    biz.order.paid   qos=1 queue=q.biz-order
throttle ops.alert.net    acme 3/3
```

## 用法

```go
subs := subscribe.NewRegistry()
if err := subs.Topic("ops.alert", 2); err != nil {
    return err
}

table := route.NewTable()
table.Register(&route.Endpoint{Name: "pager", Addr: "pager.internal:9100"})
table.AddNamed("ops.alert.", "pager")
table.SetFallback(&route.Endpoint{Name: "archive", Addr: "archive.internal:9000"})

bucket := limit.NewBucket("acme", 100)
if bucket.Allow(1) {
    addr, ok := table.Target("ops.alert.disk")
    _ = addr
    _ = ok
}
```

## 开发

```bash
go build ./...
go test ./...
go test -race ./...
```

要求 Go 1.22 及以上。

## 许可

MIT
