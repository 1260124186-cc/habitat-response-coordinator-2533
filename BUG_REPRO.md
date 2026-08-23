# 修复前故障复现（Docker）

## 项目与标准命令

该服务提供野生动物救助事件的 HTTP 协调接口。以下记录在 Docker `linux/arm64` 容器中完成。

## 环境构建与编译

```bash
docker build -f benzhi.Dockerfile -t habitat-response-013-repro .
docker run -d --name habitat-response-013-repro -p 18113:18085 habitat-response-013-repro go run ./cmd/fieldpulse --addr :18085
curl http://127.0.0.1:18113/healthz
go build ./...
```

镜像构建成功，容器内 `go build ./...` 成功，健康检查返回：

```text
{"service":"habitat-response-coordinator","status":"healthy","version":"1.0.0"}
```

## 故障触发步骤

连续两次提交相同事件编号：

```bash
curl -sS -H 'Content-Type: application/json' \
  -d '{"id":"duplicate-http","species":"hawk","location":"ridge","severity":"medium","summary":"needs assessment"}' \
  http://127.0.0.1:18113/v1/incidents
curl -sS -H 'Content-Type: application/json' \
  -d '{"id":"duplicate-http","species":"hawk","location":"ridge","severity":"medium","summary":"needs assessment"}' \
  http://127.0.0.1:18113/v1/incidents
```

## 实际错误输出

```text
{"code":"invalid_request","message":"create incident: create incident: register incident: incident duplicate-http already exists: resource conflict"}
```

## 期望行为

第二次提交应返回可区分的冲突错误（HTTP 409，错误码 `conflict`），而不是普通请求错误（HTTP 400，错误码 `invalid_request`）。
