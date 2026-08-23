# 修复前故障复现（Docker）

## 项目与标准命令

该服务提供野生动物救助事件的 HTTP 协调接口。以下记录在 Docker `linux/arm64` 容器中完成。

## 环境构建与编译

```bash
docker build -f benzhi.Dockerfile -t habitat-response-011-repro .
docker run -d --name habitat-response-011-repro -p 18111:18085 habitat-response-011-repro go run ./cmd/fieldpulse --addr :18085
curl http://127.0.0.1:18111/healthz
go build ./...
```

镜像构建成功，容器内 `go build ./...` 成功，健康检查返回：

```text
{"service":"habitat-response-coordinator","status":"healthy","version":"1.0.0"}
```

## 故障触发步骤

```bash
curl -sS -H 'Content-Type: application/json' \
  -d '{"id":"open-assigned","species":"otter","location":"river bank","severity":"high","summary":"needs transport"}' \
  http://127.0.0.1:18111/v1/incidents
curl -sS -H 'Content-Type: application/json' \
  -d '{"responder_id":"r-001"}' \
  http://127.0.0.1:18111/v1/incidents/open-assigned/assign
curl -sS -H 'Content-Type: application/json' \
  -d '{"id":"open-new","species":"owl","location":"north meadow","severity":"low","summary":"needs observation"}' \
  http://127.0.0.1:18111/v1/incidents
curl -sS http://127.0.0.1:18111/v1/incidents/open
```

## 实际错误输出

```text
{"count":0,"incidents":[]}
```

## 期望行为

开放事件列表应包含刚完成分派的 `open-assigned`（状态为 `assigned`）和仍待处理的 `open-new`（状态为 `new`），不应返回空列表。
