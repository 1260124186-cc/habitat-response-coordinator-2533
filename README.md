# Habitat Response Coordinator

Habitat Response Coordinator 是面向野生动物救助站的本地 HTTP 服务，帮助值班协调员登记救助事件、安排现场响应人员、记录处置结果，并为交接班负责人提供开放事件摘要。

## 目录结构
- `cmd/fieldpulse`：HTTP 服务入口与启动配置。
- `internal/model`：事件、响应员、分派和时间线领域实体。
- `internal/store`：内存线程安全存储。
- `internal/service`：事件生命周期和交接班业务编排。
- `internal/httpapi`：HTTP 路由与 JSON 请求响应。
- `internal/validation`：输入字段和状态校验。
- `internal/codec`：JSON 编码和错误映射。
- `internal/workflow`：时间线排序与摘要建议。
- `internal/clock`、`internal/config`：时间与运行配置抽象。

## 运行
```bash
go run ./cmd/fieldpulse --addr :8080
```
默认仅监听本机；可用 `FIELD_PULSE_ADDR` 或 `--addr` 调整地址。

## 构建与测试
```bash
go build ./...
go test ./...
```

## API
- `GET /healthz`：健康检查。
- `POST /v1/incidents`：登记事件，JSON 字段为 `id`、`species`、`location`、`severity`、`summary`。
- `GET /v1/incidents/{id}`：查询详情。
- `POST /v1/incidents/{id}/assign`：提交 `responder_id` 进行分派。
- `POST /v1/incidents/{id}/close`：提交 `resolution` 完成处置。
- `GET /v1/incidents/{id}/summary`：查询交接班摘要。
- `GET /v1/incidents/open`：查询开放事件。

服务会在进程内保留数据，重启后从空状态开始。错误响应统一为带有 `code` 和 `message` 的 JSON 对象。
