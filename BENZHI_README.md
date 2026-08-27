# habitat-response-coordinator__026 Docker 交付说明

## 项目概览
- Habitat Response Coordinator 是面向野生动物救助站的本地 HTTP 服务，帮助值班协调员登记救助事件、安排现场响应人员、记录处置结果，并为交接班负责人提供开放事件摘要。
- Go module: `example.com/habitat-response-coordinator`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/fieldpulse
```

## Docker 构建

```bash
./build_benzhi_docker.sh habitat-response-coordinator__026-benzhi linux/amd64
docker run --rm -it habitat-response-coordinator__026-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `8080`
