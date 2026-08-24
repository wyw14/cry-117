基于 Go 实现的 CableRide 项目，一款客运索道运行与救援联控服务，协调站台、车厢、线路、驱动、制动、天气联锁和救援接管。

服务以本地文件保存事件和快照，通过 JSON HTTP 接口公开运行周期、线路状态和救援状态。

使用 `go run ./cmd/cableride -addr 127.0.0.1:21217 -data ./data` 启动。

可访问 `/healthz`、`/api/operations`、`/api/line-status` 和 `/api/rescue`。
