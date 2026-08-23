# 故障复现

## 项目与标准命令

该服务提供野生动物救助事件登记与协调 HTTP 接口。以下记录在 Linux/arm64 Docker 容器中完成。

## 环境构建与编译

```bash
./build_benzhi_docker.sh go-habitat-response-coordinator__009-bug:20260823 linux/arm64
docker run --rm -it go-habitat-response-coordinator__009-bug:20260823 bash
go version
go build ./...
```

镜像构建成功；容器内输出 `go version go1.26.2 linux/arm64`，且 `go build ./...` 成功。

## 故障触发步骤

```bash
go test -race -count=1 -run TestConcurrentRegistrationAudit ./internal/service
```

## 实际错误输出

```text
WARNING: DATA RACE
--- FAIL: TestConcurrentRegistrationAudit
    testing.go:1712: race detected during execution of test
FAIL
FAIL	example.com/habitat-response-coordinator/internal/service
```

## 期望行为

多个救助事件并行登记时，跨请求的审计与计数状态应安全同步；竞态检测不应报告数据竞争。
