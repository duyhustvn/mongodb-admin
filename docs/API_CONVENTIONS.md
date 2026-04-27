# API_CONVENTIONS.md

## Base URL

```
/api/v1/
```

Swagger UI: `GET /swagger/index.html`

---

## Response Format

### Thành công

```json
{
  "success": true,
  "data": { ... }
}
```

### Thành công có pagination

```json
{
  "success": true,
  "data": [ ... ],
  "meta": {
    "total": 100,
    "page": 1,
    "page_size": 20
  }
}
```

### Lỗi

```json
{
  "success": false,
  "error": {
    "code": "ERR_COLLECTOR_TIMEOUT",
    "message": "failed to connect to node mongo2:27017: context deadline exceeded"
  }
}
```

---

## DTO Structs

Đặt trong `api/dto/`. Tách riêng request và response.

```go
// api/dto/response.go

// APIResponse là wrapper chuẩn cho mọi response
type APIResponse struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Error   *APIError   `json:"error,omitempty"`
    Meta    *Meta       `json:"meta,omitempty"`
}

type APIError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
}

type Meta struct {
    Total    int `json:"total"`
    Page     int `json:"page"`
    PageSize int `json:"page_size"`
}

// ErrorResp là helper để trả về lỗi nhanh
func ErrorResp(c echo.Context, status int, code, message string) error {
    return c.JSON(status, APIResponse{
        Success: false,
        Error: &APIError{Code: code, Message: message},
    })
}
```

---

## Swaggo Conventions

### Main file annotation (cmd/server/main.go)

```go
// @title           mongo-repl-admin API
// @version         1.0
// @description     MongoDB Replica Set Admin & Monitoring API
// @host            localhost:8080
// @BasePath        /api/v1
// @schemes         http https
```

### Handler annotation — bắt buộc đầy đủ 

```go
// GetClusterStatus godoc
// @Summary      Get replica set status
// @Description  Returns health, role, uptime, state of all replica set members.
//               Discovers topology automatically from rs.conf().
// @Tags         cluster
// @Produce      json
// @Success      200  {object}  dto.APIResponse{data=dto.ClusterStatusResponse}
// @Failure      500  {object}  dto.APIResponse{error=dto.APIError}
// @Router       /cluster/status [get]
func (h *ClusterHandler) GetClusterStatus(c echo.Context) error {
```

### Với query params

```go
// @Param  min_duration_ms  query  int     false  "Filter ops running longer than N ms"  default(1000)
// @Param  namespace        query  string  false  "Filter by namespace (db.collection)"
// @Param  op_type          query  string  false  "Filter by op type"  Enums(query,insert,update,delete,command)
```

### Với path params

```go
// @Param  node  path  string  true  "Node host:port (e.g. mongo1:27017)"
```

### Với request body

```go
// @Param  request  body  dto.ReconfigRequest  true  "Reconfig payload"
```

### Dry-run endpoints

```go
// @Param   dry_run  query  bool  false  "If true, return expected changes without executing"
// @Success 200  {object}  dto.APIResponse{data=dto.StepDownResult}
```

### Tags phân nhóm
- `cluster` — cluster-level read operations
- `nodes` — per-node read operations
- `analysis` — analyzer output
- `actions` — write/execute operations (Phase 2)
- `audit` — audit log (Phase 2)
- `alerts` — alert rules và history (Phase 3)

---

## Common Query Parameters

| Param | Type | Dùng ở đâu |
|---|---|---|
| `dry_run` | bool | Mọi write endpoint |
| `node` | string | Filter kết quả theo node cụ thể |
| `since` | string | Time range: `1h`, `30m`, `2006-01-02T15:04:05Z` |
| `until` | string | End of time range |
| `limit` | int | Giới hạn số kết quả, default 50 |
| `page` | int | Pagination |

---

## HTTP Status Codes

| Code | Dùng khi |
|---|---|
| 200 | Thành công |
| 400 | Input không hợp lệ (`ERR_VALIDATION_*`) |
| 403 | Guardrail từ chối (`ERR_GUARDRAIL_*`) |
| 404 | Node/resource không tìm thấy |
| 500 | Lỗi collector, analyzer, executor |
| 503 | Không connect được tới MongoDB |

---

## Node Identifier Format

Node được identify bằng `host:port` string, ví dụ `mongo1:27017`.

Khi dùng làm path param, encode colon: `mongo1%3A27017`
Hoặc dùng query param thay thế nếu cần tránh encoding issue.
