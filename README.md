# go-fenceguard

分布式栅栏令牌防护：纪元栅栏、过期持有者检测、锁续期与存储侧写入校验。

## Build / Test

```bash
go build ./...
go test ./... -count=1
```

## Daemon

```bash
go run ./cmd/fenced -addr :8225
```

管理页：http://127.0.0.1:8225/
