基于 Go 实现的 CastFlow 项目，一款钢铁连铸工序联控服务，协调浇次、铸流设备、安全联锁与恢复。

服务使用本地文件保存运行事件和快照，不依赖外部数据库。启动后提供四个操作页面、JSON API 与健康探测。

构建：`go build -mod=vendor ./...`

运行：`go run -mod=vendor ./cmd/castflow`

默认监听 `127.0.0.1:8080`，可通过 `CASTFLOW_ADDR` 和 `CASTFLOW_DATA_DIR` 调整监听地址与数据目录。
