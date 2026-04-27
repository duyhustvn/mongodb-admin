# CLAUDE.md — mongo-repl-admin

> Hướng dẫn làm việc với project này dành cho Claude Code.
> Đọc file này trước khi bắt đầu bất kỳ task nào.

---

## Project Overview

**mongo-repl-admin** là tool quản lý và monitoring MongoDB Replica Set, cung cấp REST API (Phase 1–2) và CLI (Phase 3).

- **Framework**: Go + Echo v4
- **API Docs**: Swaggo (comments → Swagger UI)
- **Target**: Quản trị replica set — observe, diagnose, act

---

## Đọc thêm

| File | Mô tả |
|---|---|
| `docs/ARCHITECTURE.md` | Cấu trúc thư mục, layer design, dependency flow |
| `docs/PHASES.md` | Roadmap chi tiết từng phase |
| `docs/API_CONVENTIONS.md` | Quy ước response, error format, Swaggo comment style |
| `docs/SKILLS.md` | Patterns & snippets tái sử dụng cho Go + Echo + Mongo |

---

## Tech Stack

```
go 1.22+
github.com/labstack/echo/v4
github.com/swaggo/swag (swag init)
github.com/swaggo/echo-swagger
go.mongodb.org/mongo-driver/v2
github.com/spf13/viper        (config)
go.uber.org/zap               (logging)
```

---

## Cấu trúc thư mục

```
mongo-repl-admin/
├── CLAUDE.md
├── docs/
│   ├── ARCHITECTURE.md
│   ├── PHASES.md
│   ├── API_CONVENTIONS.md
│   └── SKILLS.md
├── cmd/
│   └── server/
│       └── main.go           # Entrypoint, khởi động Echo server
├── internal/
│   ├── config/               # Viper config loader
│   ├── collector/            # Thu thập metrics từ MongoDB nodes
│   ├── analyzer/             # Phân tích dữ liệu, gợi ý, chẩn đoán
│   ├── executor/             # Thực thi admin operations (có guardrails)
│   ├── audit/                # Ghi log mọi write operation
│   └── alert/                # Alert rules engine, webhook push
├── api/
│   ├── handler/              # Echo handler functions
│   ├── middleware/           # Auth, logging, rate limit middleware
│   └── dto/                  # Request/Response structs (với Swaggo annotations)
├── swagger/                  # Auto-generated bởi swag init (không edit tay)
├── config.yaml               # Config mẫu
└── Makefile
```

---

## Quy tắc bắt buộc

### 1. Mọi handler phải có Swaggo comment đầy đủ
```go
// GetClusterStatus godoc
// @Summary      Get replica set status
// @Description  Returns health, role, uptime of all nodes
// @Tags         cluster
// @Produce      json
// @Success      200  {object}  dto.ClusterStatusResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /api/v1/cluster/status [get]
func (h *ClusterHandler) GetClusterStatus(c echo.Context) error {
```

### 2. Response format thống nhất — luôn dùng `dto.APIResponse`
```go
// Success
return c.JSON(http.StatusOK, dto.APIResponse{
    Success: true,
    Data:    payload,
})

// Error — dùng helper
return dto.ErrorResp(c, http.StatusInternalServerError, "ERR_COLLECTOR", err.Error())
```

### 3. Business logic KHÔNG đặt trong handler
- Handler chỉ: parse request → gọi service → format response
- Logic đặt trong `internal/collector`, `internal/analyzer`, `internal/executor`

### 4. Dry-run cho mọi write operation
- Mọi endpoint write đều nhận query param `?dry_run=true`
- Khi dry-run: tính toán và trả về `expected_changes`, không thực thi

### 5. Audit log tự động
- Mọi POST/PATCH request đi qua middleware audit
- Không gọi audit service thủ công trong handler

### 6. Lỗi từ MongoDB phải được wrap
```go
// Không làm thế này
return err

// Làm thế này
return fmt.Errorf("collector.GetReplicaStatus: %w", err)
```

### 7. Không hardcode connection string hay credential
- Mọi config đọc từ `config.yaml` qua Viper
- Sensitive values hỗ trợ env override: `MONGO_ADMIN_<KEY>`

---

## Makefile targets

```bash
make run          # go run ./cmd/server
make swagger      # swag init -g cmd/server/main.go
make build        # go build -o bin/mongo-admin ./cmd/server
make test         # go test ./...
make lint         # golangci-lint run
```

---

## Config mẫu (config.yaml)

```yaml
server:
  port: 8080
  env: development

mongodb:
  clusters:
    - name: prod-rs
      hosts:
        - "mongo1:27017"
        - "mongo2:27017"
        - "mongo3:27017"
      auth:
        username: "admin"
        password: ""        # override bằng env MONGO_ADMIN_MONGODB_CLUSTERS_0_AUTH_PASSWORD
        auth_source: "admin"
      poll_interval_seconds: 30

thresholds:
  replication_lag_warn_seconds: 10
  replication_lag_critical_seconds: 60
  oplog_headroom_warn_hours: 24
  connection_spike_ratio: 2.0
```

---

## Không làm những việc sau

- Không tự generate swagger folder (chạy `make swagger`)
- Không dùng `panic` trong handler hay service
- Không gọi `os.Exit` ngoài `main.go`
- Không bỏ qua error từ MongoDB driver
- Không viết raw query string — dùng `bson.D` hoặc `bson.M`
- Không skip Swaggo annotation vì "chưa cần docs"
