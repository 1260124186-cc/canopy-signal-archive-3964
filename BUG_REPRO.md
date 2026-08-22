# 并发采样归档复现

## 项目与标准命令
Go HTTP 服务，使用 `go test -race -count=1 -run TestCandidate002ConcurrentRequests ./internal/httpapi` 复现。

## 环境构建与编译
执行 `go build ./...`。

## 故障触发步骤
创建调查批次后，同时上传多个样本、查询摘要和读取监控计数。

## 实际错误输出
race 检测报告共享样本或监控计数存在 data race，定向测试失败。

## 期望行为
并发归档和查询保持线程安全，样本计数完整。
