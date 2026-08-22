# 复核后仍可上传复现

## 项目与标准命令
Go HTTP 服务，使用 `go test -count=1 -run TestCandidate006ReviewedSurveyRejectsSamples ./internal/httpapi` 复现。

## 环境构建与编译
执行 `go build ./...`。

## 故障触发步骤
完成一次正常复核后，再向同一批次上传样本。

## 实际错误输出
上传仍返回创建成功。

## 期望行为
复核完成的批次拒绝新样本。
