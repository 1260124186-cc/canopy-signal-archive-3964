# Candidate 014

- 机制：resource_lifecycle
- 公开入口：GET /v1/surveys/{id}/summary
- 预期红测：go test -count=1 -run TestCandidate014SummaryResourceSurvivesRepeatedReads ./internal/httpapi
- 现象：同一调查第二次及之后查询摘要返回 summary builder resource is closed。
