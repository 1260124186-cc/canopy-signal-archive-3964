# Candidate 016

- 机制：concurrency
- 公开入口：POST /v1/surveys/{id}/samples
- 预期红测：go test -count=1 -run TestCandidate016ConcurrentUploadsDoNotRejectValidSamples ./internal/httpapi
- 现象：并发上传返回 conflict，最终摘要样本数少于成功提交的请求数。
