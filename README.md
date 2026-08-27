基于 Go 实现的氯碱电解槽调度 Web 项目，一款后端服务，处理槽组负荷校验、母线指令与电解批次落库。

# ChlorCell Bank

氯碱电解槽 / 槽组负荷指令调度投递

Read `PROJECT.md` for the product scope, who uses it, and what the records mean. This is not a generic CMS.

## Run

```bash
set GOTOOLCHAIN=local
set CGO_ENABLED=0
go test ./... -count=1
go run ./cmd/server -addr 127.0.0.1:8080 -db ./data.sqlite
go run ./cmd/seed -db ./data.sqlite
```

Open http://127.0.0.1:8080/ for the console.
