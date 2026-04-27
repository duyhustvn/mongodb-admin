# PHASES.md

## Phase 1 — Observe API ✅ Hoàn thành

> Mục tiêu: Đọc toàn bộ trạng thái cluster qua API. Không write, không thay đổi.

### Endpoints cần build

#### Cluster
- [x] `GET /api/v1/cluster/status` — Trạng thái replica set, role từng node, health, uptime
- [x] `GET /api/v1/cluster/replication` — Lag từng secondary, oplog window, sync source

#### Nodes
- [x] `GET /api/v1/nodes` — List tất cả nodes trong replica set
- [x] `GET /api/v1/nodes/:node/metrics` — Connections, opcounters, memory, cache, queue, network
- [x] `GET /api/v1/nodes/:node/operations` — currentOp với filter (duration, namespace, type)
- [x] `GET /api/v1/nodes/:node/indexes` — Index stats từng collection, unused index detection
- [x] `GET /api/v1/nodes/:node/profiler` — Slow queries từ system.profile

#### Analysis
- [x] `GET /api/v1/analysis/replication` — Đánh giá replication health, cảnh báo nếu lag cao
- [x] `GET /api/v1/analysis/indexes` — Gợi ý index dựa trên slow query + COLLSCAN
- [x] `GET /api/v1/analysis/locks` — Lock contention analysis

### Definition of Done — Phase 1
- [x] Tất cả endpoints có Swaggo comment đầy đủ
- [x] `make swagger` chạy thành công, Swagger UI accessible tại `/swagger/index.html`
- [x] Mỗi endpoint có ít nhất 1 unit test cho handler và 1 cho collector
- [x] Config YAML có thể override toàn bộ bằng env vars
- [x] Chạy được với replica set 3 node local (Docker Compose)

---

## Phase 2 — Act API

> Mục tiêu: Thực thi admin operations an toàn với guardrails và dry-run.

### Endpoints cần build

#### Cluster Operations
- [ ] `POST /api/v1/cluster/stepdown` — Step down primary
  - Pre-check: majority healthy, max lag < threshold
  - Params: `timeout_secs`, `dry_run`
- [ ] `POST /api/v1/cluster/reconfig` — Thay đổi replica set config
  - Body: full hoặc partial member config
  - Dry-run: trả về diff cũ vs mới
  - Pre-check: validate config hợp lệ

#### Node Operations
- [ ] `POST /api/v1/nodes/:node/freeze` — Freeze secondary
  - Params: `duration_secs`, `dry_run`
  - Pre-check: node đang ở state SECONDARY
- [ ] `POST /api/v1/operations/:opid/kill` — Kill operation
  - Pre-check: opid tồn tại, không phải system op
  - Whitelist namespace configurable

#### Audit
- [ ] `GET /api/v1/audit` — Query audit log (filter: action, node, time range, user)

### Definition of Done — Phase 2
- Mọi write operation đều có dry-run hoạt động đúng
- Audit log ghi đầy đủ kể cả khi operation thất bại
- Guardrails trả về `ERR_GUARDRAIL_*` rõ ràng khi từ chối
- Integration test với replica set thật

---

## Phase 3 — Alert & Persist

> Mục tiêu: Chạy nền, tự phát hiện vấn đề, alert và lưu lịch sử.

### Components

#### Alert Engine
- [ ] Rule definition trong config.yaml
- [ ] Built-in rules: node down, lag spike, connection spike, election detected
- [ ] Dedup + cooldown
- [ ] Webhook: Slack, Telegram, generic HTTP

#### Metrics Persistence
- [ ] Time-series storage (SQLite cho đơn giản, có thể swap sang Postgres)
- [ ] `GET /api/v1/metrics/history` — Query metrics theo time range
- [ ] Retention policy configurable

---

## Phase 4 — CLI

> Mục tiêu: Wrap toàn bộ API bằng CLI cho ops team dùng terminal.

> **Lưu ý**: CLI không gọi MongoDB trực tiếp — chỉ gọi API server.

### Design
- Dùng `cobra` hoặc `urfave/cli`
- Output: table (default) và JSON (`--json` flag)
- Config: đọc từ `~/.mongo-admin/config.yaml` hoặc flag `--server`

### Commands mẫu
```bash
mongo-admin cluster status
mongo-admin cluster replication
mongo-admin nodes list
mongo-admin nodes metrics mongo1:27017
mongo-admin ops list --min-duration 5s
mongo-admin ops kill <opid>
mongo-admin cluster stepdown --dry-run
mongo-admin audit list --since 1h
```

---

## Không nằm trong scope

- Auto-remediation (quá nguy hiểm cho v1)
- Sharded cluster support (chỉ replica set)
- Custom dashboard / visualization (dùng Grafana + Prometheus exporter nếu cần)
- User management / RBAC cho tool (Phase 4+ nếu cần)
