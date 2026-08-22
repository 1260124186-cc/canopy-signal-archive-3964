# Candidate 015

- 机制：error_propagation
- 公开入口：POST /v1/surveys/{id}/samples
- 预期红测：go test -count=1 -run TestCandidate015AlertDoesNotPoisonLaterIngestion ./internal/httpapi
- 现象：同一调查后续普通样本被错误返回 conflict，而另一调查也可能继承同一累计错误。
