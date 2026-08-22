# 修复前故障复现（Docker）

## 项目与标准命令

项目为 Canopy Signal Archive。使用 Go 1.26.2 的 Docker 镜像在 `linux/arm64` 平台构建，标准构建命令为：

```bash
go build ./...
```

服务以 `go run ./cmd/server --addr 127.0.0.1:18090` 启动后，通过 HTTP 接口执行复现步骤。

## 环境构建与编译

Docker 构建使用官方 `golang:1.26.2` 镜像，执行 `go build ./...` 成功；容器内 `go version` 输出为 `go version go1.26.2 linux/arm64`。

## 故障触发步骤

1. 创建第一条调查，上传异常频段片段并完成复核。
2. 创建一条新的普通调查。
3. 向新的调查上传一条正常频段片段。

## 实际错误输出

新建普通调查时已经呈现异常状态，随后正常上传被拒绝，完整响应为：

```text
POST /v1/surveys -> 201 {"id":"survey-0002","name":"Routine ridge","location":"south","started_at":"2026-01-11T06:00:00Z","status":"needs-attention","version":1}
POST /v1/surveys/survey-0002/samples -> 409 {"error":"survey is closed: attention carryover"}
```

## 期望行为

每条新调查都应从独立的采集状态开始。前一条调查的风险复核不应改变新调查的初始状态，也不应阻止其上传正常片段。
