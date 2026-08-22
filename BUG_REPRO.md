# 摘要污染复核复现

## 项目与标准命令
Go HTTP 服务，使用 `go test -count=1 -run TestCandidate005SummaryDoesNotContaminateReview ./internal/httpapi` 复现。

## 环境构建与编译
执行 `go build ./...`。

## 故障触发步骤
加入一个正常样本，先读取摘要，再提交复核。

## 实际错误输出
复核结果变为 needs-attention。

## 期望行为
摘要读取应为只读，不改变后续复核。
