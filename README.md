# Canopy Signal Archive

Canopy Signal Archive 是一个本地 Go HTTP 服务，面向野外生态声学调查团队。调查员创建调查批次并上传采样元数据，复核员确认分类与风险，研究协调员查询汇总。

## 目录
- `cmd/server`：HTTP 服务入口。
- `internal/domain`：调查、样本和摘要实体。
- `internal/store`：内存存储和事务边界。
- `internal/ingest`、`internal/classify`：采样规范化与信号分类。
- `internal/review`、`internal/service`：复核策略和业务编排。
- `internal/httpapi`：路由、解码和响应。
- `internal/export`、`internal/telemetry`：归档清单与运行观测。

## 运行
```bash
go run ./cmd/server --addr :8080
```
默认监听 `:8080`，也可以通过 `--addr` 指定地址。服务只使用内存数据，不依赖环境变量或外部服务。

## 构建与测试
```bash
go build ./...
go test ./...
```

## API 示例
```bash
curl http://localhost:8080/healthz
curl -X POST http://localhost:8080/v1/surveys -H 'content-type: application/json' -d '{"name":"Dawn Ridge","location":"north-canopy","started_at":"2026-01-10T06:00:00Z"}'
```
