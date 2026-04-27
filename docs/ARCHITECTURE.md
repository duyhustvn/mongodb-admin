# ARCHITECTURE.md

## Layer Design

```
┌─────────────────────────────────────┐
│           Echo HTTP Layer           │
│   api/handler  │  api/middleware    │
└──────────────┬──────────────────────┘
               │ gọi
┌──────────────▼──────────────────────┐
│           Service Layer             │
│  collector │ analyzer │ executor    │
└──────────────┬──────────────────────┘
               │ gọi
┌──────────────▼──────────────────────┐
│        MongoDB Driver Layer         │
│   go.mongodb.org/mongo-driver/v2    │
└─────────────────────────────────────┘
```

**Nguyên tắc dependency:**
- Handler chỉ import từ `api/dto` và `internal/*`
- `internal/*` không import từ `api/*`
- Không có circular dependency giữa các internal package

---

## Package Responsibilities

### `internal/config`
- Load `config.yaml` bằng Viper
- Expose typed struct `Config`, `ClusterConfig`, `ThresholdConfig`
- Hỗ trợ env override với prefix `MONGO_ADMIN_`

### `internal/collector`
- Kết nối từng node theo topology discovery từ `rs.conf()`
- Fan-out song song (goroutine per node) với timeout
- Trả về raw data — không phân tích, không gợi ý
- Xử lý failover: nếu primary đổi giữa chừng thì retry với node mới

Interface mẫu:
```go
type Collector interface {
    GetReplicaSetStatus(ctx context.Context) (*ReplicaSetStatus, error)
    GetNodeMetrics(ctx context.Context, host string) (*NodeMetrics, error)
    GetActiveOperations(ctx context.Context, host string, filter OpFilter) ([]Operation, error)
    GetIndexStats(ctx context.Context, host string, db, collection string) ([]IndexStat, error)
    GetProfilerEntries(ctx context.Context, host string, db string, limit int) ([]ProfilerEntry, error)
}
```

### `internal/analyzer`
- Nhận raw data từ collector, trả về findings + recommendations
- Không kết nối MongoDB trực tiếp
- Stateless — mỗi call tự chứa đủ context

Interface mẫu:
```go
type Analyzer interface {
    AnalyzeReplication(status *collector.ReplicaSetStatus) *ReplicationAnalysis
    SuggestIndexes(profiler []collector.ProfilerEntry) []IndexSuggestion
    DetectUnusedIndexes(stats []collector.IndexStat) []UnusedIndex
    AnalyzeLockContention(ops []collector.Operation) *LockAnalysis
}
```

### `internal/executor`
- Thực thi admin command — tất cả đều có guardrails
- Mỗi operation có method `Validate(ctx) error` chạy trước khi `Execute(ctx) error`
- Trả về `ExecutionResult` gồm: dry_run flag, expected_changes, actual_result, duration

### `internal/audit`
- Middleware-driven: handler không gọi trực tiếp
- Lưu vào SQLite (mặc định) hoặc MongoDB collection `_admin.audit_log`
- Schema: `timestamp`, `action`, `node`, `user`, `request_payload`, `result`, `error`

### `internal/alert`
- Polling loop riêng biệt, không block HTTP server
- Rule engine: evaluate rules theo interval, emit alert nếu condition thỏa
- Dedup bằng alert fingerprint + cooldown window

---

## Request Flow (ví dụ GET /cluster/status)

```
HTTP Request
    │
    ▼
Echo Router
    │
    ▼
Middleware chain: RequestID → Logger → Auth (future)
    │
    ▼
ClusterHandler.GetClusterStatus()
    │  parse params
    ▼
collector.GetReplicaSetStatus(ctx)
    │  fan-out goroutines to each node
    ▼
analyzer.AnalyzeReplication(raw)
    │
    ▼
dto.ClusterStatusResponse  (map từ internal types → API types)
    │
    ▼
c.JSON(200, dto.APIResponse{Success: true, Data: response})
```

---

## Error Handling Strategy

```
MongoDB Error
    │
    ▼ wrap với context
internal/collector error ("collector.GetReplicaStatus: ...")
    │
    ▼ map sang HTTP error
api/handler  →  dto.ErrorResp(c, 500, "ERR_COLLECTOR", msg)
```

Error codes dùng prefix theo layer:
- `ERR_COLLECTOR_*` — lỗi khi thu thập dữ liệu
- `ERR_ANALYZER_*` — lỗi phân tích
- `ERR_EXECUTOR_*` — lỗi thực thi
- `ERR_VALIDATION_*` — lỗi validate input
- `ERR_GUARDRAIL_*` — guardrail từ chối operation

---

## Concurrency Model

- Mỗi HTTP request có context riêng với deadline
- Collector fan-out dùng `errgroup.Group` với shared context
- Alert polling chạy trong goroutine riêng, nhận shutdown signal qua `context.Cancel`
- Không dùng global state — dependency injection qua constructor
