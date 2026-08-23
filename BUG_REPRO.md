# 项目与标准命令

项目：Habitat Response Coordinator。

标准复现命令：

```bash
go test -count=1 -run TestSummaryKeepsAssignmentBoundToItsIncident ./internal/httpapi
```

# 环境构建与编译

本机平台为 `linux/arm64`。已在 `golang:1.26.2` 容器中执行：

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

登记两条救助事件并分别分派不同响应员，然后查询第一条事件的交接班摘要。执行标准复现命令。

# 实际错误输出

```text
--- FAIL: TestSummaryKeepsAssignmentBoundToItsIncident (0.00s)
    handover_assignment_regression_test.go:18: assignment={IncidentID: ResponderID:r-002} body={"assignment":{"incident_id":"","responder_id":"r-002"},"incident":{"id":"first-handover","species":"owl","location":"grove","severity":"medium","summary":"check","status":"assigned","created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z","assignment_id":"asg-first-handover"},"next_step":"begin field work","summary":"first-handover [normal] at grove: check; next: begin field work","timeline":["0001-01-01T00:00:00Z created by coordinator: check","0001-01-01T00:00:00Z assigned by r-001: assigned Mina Chen"]}
FAIL
FAIL	example.com/habitat-response-coordinator/internal/httpapi	0.437s
FAIL
```

# 期望行为

每条事件的交接班摘要都只能展示它自身的分派记录，分派中的事件编号和响应员必须与被查询事件一致。
