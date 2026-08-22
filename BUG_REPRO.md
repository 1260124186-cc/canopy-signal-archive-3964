# 修复前故障复现（Docker）

## 项目与标准命令

项目为 Canopy Signal Archive。使用 Go 1.26.2 的 Docker 镜像在 `linux/arm64` 平台构建，标准构建命令为：

```bash
go build ./...
```

服务以 `go run ./cmd/server --addr 127.0.0.1:18091` 启动后，通过 HTTP 接口执行复现步骤。

## 环境构建与编译

Docker 构建使用官方 `golang:1.26.2` 镜像，执行 `go build ./...` 成功；容器内 `go version` 输出为 `go version go1.26.2 linux/arm64`。

## 故障触发步骤

1. 创建一条调查并上传正常片段。
2. 提交一次缺少复核人信息的复核请求。
3. 补全复核人信息后，对同一调查再次提交复核。

## 实际错误输出

第一次请求提示缺少必要信息；补全后重试仍然失败，完整响应为：

```text
POST /v1/surveys/survey-0001/review -> 500 {"error":"reviewer is required"}
POST /v1/surveys/survey-0001/review -> 500 {"error":"survey cannot be reviewed from collecting"}
```

## 期望行为

格式不完整的复核请求应只被当前请求拒绝。补全必要信息后，同一仍处于采集状态的调查应能完成复核。
