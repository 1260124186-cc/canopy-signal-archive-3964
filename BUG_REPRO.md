# 取消复核仍保存复现

## 项目与标准命令
Go HTTP 服务，使用 `go test -count=1 -run TestCandidate003CanceledReviewDoesNotPersist ./internal/httpapi` 复现。

## 环境构建与编译
执行 `go build ./...`。

## 故障触发步骤
创建并加入样本后，使用已取消的请求上下文提交复核。

## 实际错误输出
请求仍然成功或后续摘要显示批次已经复核。

## 期望行为
取消的复核不能写入状态或意见。
