# 复核后摘要清空复现

## 项目与标准命令
Go HTTP 服务，使用 `go test -count=1 -run TestCandidate004ReviewedSummaryKeepsSamples ./internal/httpapi` 复现。

## 环境构建与编译
执行 `go build ./...`。

## 故障触发步骤
创建调查、加入一个样本、完成复核后读取摘要。

## 实际错误输出
摘要中的样本数量为 0。

## 期望行为
复核不应删除或隐藏已归档样本。
