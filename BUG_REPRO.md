# 故障复现

## 项目与标准命令

该服务提供野生动物救助事件的 HTTP 协调接口。以下记录在 Linux/arm64 Docker 容器中完成。

## 环境构建与编译

```bash
./build_benzhi_docker.sh go-habitat-response-coordinator__005-bug:20260823 linux/arm64
docker run --rm -it go-habitat-response-coordinator__005-bug:20260823 bash
go version
go build ./...
```

镜像构建成功；容器内输出 `go version go1.26.2 linux/arm64`，且 `go build ./...` 成功。

## 故障触发步骤

```bash
go test -count=1 -run TestSummaryDoesNotContaminateTimelineSlices ./internal/httpapi
```

## 实际错误输出

```text
--- FAIL: TestSummaryDoesNotContaminateTimelineSlices
    timeline_alias_regression_test.go:19: caller slice reordered
    timeline_alias_regression_test.go:34: stored timeline contaminated
FAIL
FAIL	example.com/habitat-response-coordinator/internal/httpapi
```

## 期望行为

详情或摘要请求组合时间线时，不应改变调用方随后读取到的事件顺序，也不应污染存储中的时间线顺序。
