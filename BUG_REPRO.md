# 项目与标准命令

项目：Habitat Response Coordinator。

标准复现命令：

```bash
go test -count=1 -run TestOfflineResponderCannotBeAssigned ./internal/httpapi
```

# 环境构建与编译

本机平台为 `linux/arm64`。已在 `golang:1.26.2` 容器中执行构建验证：

```bash
go version
go build ./...
```

实际版本输出：

```text
go version go1.26.2 linux/arm64
```

`go build ./...` 成功。

# 故障触发步骤

将响应员 `r-001` 标记为离线，创建一条救助事件，然后调用分派接口把该事件交给 `r-001`。执行标准复现命令。

# 实际错误输出

```text
--- FAIL: TestOfflineResponderCannotBeAssigned (0.00s)
    offline_responder_regression_test.go:20: assign=200 body={"assignment":{"id":"asg-offline-route","incident_id":"offline-route","responder_id":"r-001","status":"active","assigned_at":"2026-08-23T17:00:00Z"},"incident":{"id":"offline-route","species":"owl","location":"grove","severity":"high","summary":"wing injury","status":"assigned","created_at":"2026-08-23T17:00:00Z","updated_at":"2026-08-23T17:00:00Z","assignment_id":"asg-offline-route"},"status":"assigned"}
FAIL
FAIL	example.com/habitat-response-coordinator/internal/httpapi	0.440s
FAIL
```

# 期望行为

离线响应员的分派请求应被拒绝，事件保持未分派，离线状态不应被改写；可用响应员仍应可以正常接受分派。
