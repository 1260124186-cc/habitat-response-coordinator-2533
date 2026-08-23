# 已关闭事件重新出现在开放列表

## 前提

在仓库根目录使用 Go 工具链运行服务或测试。服务默认通过内存仓库存储数据。

## 复现步骤

1. 创建一条救助事件。
2. 为该事件分派可用响应员。
3. 使用非空处置说明关闭事件，关闭接口返回成功且事件状态为 `closed`。
4. 查询 `GET /v1/incidents/open`。

## 含缺陷版本的错误结果

开放列表仍返回这条 `closed` 事件；只要 `resolution` 非空，列表的 `count` 会包含它。交接班因而把已完成的事件视为仍待处理。

## 预期结果

开放列表仅包含 `new`、`assigned` 或 `in_progress` 事件。无论关闭事件是否保存处置说明，状态为 `closed` 的事件都不能重新出现在该列表中。

## 定向验证

```bash
go test -count=1 -run TestOpenEndpointExcludesClosedIncidentWithResolution ./internal/httpapi
go test -count=1 -run TestRepositoryOpenListExcludesClosedResolvedIncident ./internal/store
```
