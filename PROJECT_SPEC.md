# Canopy Signal Archive

## 项目目标
为野外生态声学调查团队提供一个本地可运行的信号归档服务，统一接收调查批次与声学样本，完成规范化、分类、人工复核和摘要查询。

## 用户角色
- 调查员：创建调查批次并上传采样片段。
- 复核员：查看样本分类结果并确认调查批次。
- 研究协调员：查询批次摘要并导出归档清单。

## 核心实体
- Survey：一次有明确地点和时间范围的野外调查。
- Sample：调查中的一段声学采样元数据。
- Review：复核员对调查批次的状态确认。

## 业务流程
1. create-survey：调查员创建批次，校验名称、地点和开始时间，得到 collecting 状态的批次。
2. ingest-sample：调查员向 collecting 批次加入采样片段，系统规范化传感器标识、计算质量分数并分类。
3. review-survey：复核员提交复核意见，系统重新读取批次样本、聚合风险并把状态转为 reviewed 或 needs-attention。
4. inspect-summary：研究协调员查询批次摘要，得到样本数、类别计数、风险标签与复核状态。

## 状态与规则
调查批次从 collecting 开始；只有 collecting 批次可加入样本；reviewed 和 needs-attention 批次不可再加入样本。样本时长必须在 100 到 3,600,000 毫秒之间，峰值频率必须在 20 到 22,000 Hz 之间。高风险样本会使批次复核结果进入 needs-attention。

## 接口与验证
- GET /healthz：健康检查。
- POST /v1/surveys：创建调查批次。
- POST /v1/surveys/{id}/samples：加入样本。
- POST /v1/surveys/{id}/review：提交复核。
- GET /v1/surveys/{id}/summary：查询摘要。
所有接口返回 JSON；运行清单会从真实 HTTP 入口依次验证四个工作流。
