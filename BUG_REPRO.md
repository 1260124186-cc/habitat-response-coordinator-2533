# Bug reproduction

1. 通过 `POST /v1/incidents` 创建事件 `single-owner`。
2. 使用 `POST /v1/incidents/single-owner/assign` 先分派 `r-001`，再分派 `r-002`。
3. Bug 环境错误返回第二次分派成功；正确行为是 HTTP 409。
4. 对独立的单负责人事件完成分派与 `POST /close`，再读取 `GET /v1/incidents/{id}`。
5. Bug 环境仍显示 assignment 为 `active` 且缺少 `released_at`；正确行为应为 `released`。

执行 `verify_cmds.txt` 中的定向 HTTP handler 测试可稳定复现。
