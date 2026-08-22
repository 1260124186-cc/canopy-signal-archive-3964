# canopy-signal-archive-3964 Docker 交付说明

## 项目概览
- Canopy Signal Archive 是一个本地 Go HTTP 服务，面向野外生态声学调查团队。调查员创建调查批次并上传采样元数据，复核员确认分类与风险，研究协调员查询汇总。
- Go module: `example.com/canopy-signal-archive`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/server
```

## Docker 构建

```bash
./build_benzhi_docker.sh canopy-signal-archive-3964-benzhi linux/amd64
docker run --rm -it canopy-signal-archive-3964-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `440`, `900`, `8080`, `18080`
