# redact

按名字登记字面替换规则，出现该片段就换成 `[name]`，多规则按登记顺序应用。

```go
m := redact.New()
_ = m.Add("token", "s3cret")
out := m.Apply("x s3cret y")
```

演示命令：

```bash
go run ./cmd/redact "keep secret safe"
```
