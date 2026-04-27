# SKILLS.md — Patterns & Snippets

> Tái sử dụng các pattern này trong project. Claude Code nên follow những pattern dưới đây thay vì tự phát minh lại.

---

## Echo Server Setup

```go
// cmd/server/main.go
func main() {
    cfg := config.Load()

    e := echo.New()
    e.HideBanner = true

    // Middleware
    e.Use(middleware.RequestID())
    e.Use(middleware.Recover())
    e.Use(echomiddleware.ZapLogger(logger))

    // Swagger
    e.GET("/swagger/*", echoSwagger.WrapHandler)

    // Routes
    v1 := e.Group("/api/v1")
    handler.RegisterClusterRoutes(v1, deps)
    handler.RegisterNodeRoutes(v1, deps)

    // Graceful shutdown
    go func() {
        if err := e.Start(":" + cfg.Server.Port); err != nil && err != http.ErrServerClosed {
            logger.Fatal("server error", zap.Error(err))
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, os.Interrupt)
    <-quit

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    e.Shutdown(ctx)
}
```

---

## Handler Pattern

```go
// api/handler/cluster.go

type ClusterHandler struct {
    collector collector.Collector
    analyzer  analyzer.Analyzer
}

func NewClusterHandler(c collector.Collector, a analyzer.Analyzer) *ClusterHandler {
    return &ClusterHandler{collector: c, analyzer: a}
}

func RegisterClusterRoutes(g *echo.Group, h *ClusterHandler) {
    g.GET("/cluster/status", h.GetClusterStatus)
    g.GET("/cluster/replication", h.GetReplication)
}

// GetClusterStatus godoc
// @Summary      Get replica set status
// @Tags         cluster
// @Produce      json
// @Success      200  {object}  dto.APIResponse{data=dto.ClusterStatusResponse}
// @Failure      500  {object}  dto.APIResponse{error=dto.APIError}
// @Router       /cluster/status [get]
func (h *ClusterHandler) GetClusterStatus(c echo.Context) error {
    ctx := c.Request().Context()

    status, err := h.collector.GetReplicaSetStatus(ctx)
    if err != nil {
        return dto.ErrorResp(c, http.StatusInternalServerError, "ERR_COLLECTOR_STATUS", err.Error())
    }

    analysis := h.analyzer.AnalyzeReplication(status)

    return c.JSON(http.StatusOK, dto.APIResponse{
        Success: true,
        Data:    dto.MapClusterStatus(status, analysis),
    })
}
```

---

## MongoDB Connection Pool Pattern

```go
// internal/collector/client.go

type MongoClient struct {
    clients map[string]*mongo.Client  // host -> client
    mu      sync.RWMutex
}

func NewMongoClient(cfg config.ClusterConfig) (*MongoClient, error) {
    mc := &MongoClient{clients: make(map[string]*mongo.Client)}

    for _, host := range cfg.Hosts {
        uri := fmt.Sprintf("mongodb://%s:%s@%s/?authSource=%s",
            cfg.Auth.Username, cfg.Auth.Password, host, cfg.Auth.AuthSource)

        opts := options.Client().ApplyURI(uri).
            SetConnectTimeout(5 * time.Second).
            SetServerSelectionTimeout(5 * time.Second).
            SetDirect(true)  // Quan trọng: direct=true để connect đúng node, không redirect

        client, err := mongo.Connect(opts)
        if err != nil {
            return nil, fmt.Errorf("connect to %s: %w", host, err)
        }
        mc.clients[host] = client
    }
    return mc, nil
}
```

---

## Fan-out Pattern (poll nhiều node song song)

```go
// internal/collector/fanout.go

func (c *Collector) collectAllNodes(ctx context.Context) (map[string]*NodeMetrics, error) {
    g, ctx := errgroup.WithContext(ctx)
    results := sync.Map{}

    for host, client := range c.clients {
        host, client := host, client  // capture loop vars
        g.Go(func() error {
            metrics, err := c.collectNode(ctx, host, client)
            if err != nil {
                // Không fail toàn bộ nếu 1 node lỗi — ghi nhận lỗi vào result
                results.Store(host, &NodeMetrics{Host: host, Error: err.Error()})
                return nil
            }
            results.Store(host, metrics)
            return nil
        })
    }

    if err := g.Wait(); err != nil {
        return nil, err
    }

    out := make(map[string]*NodeMetrics)
    results.Range(func(k, v any) bool {
        out[k.(string)] = v.(*NodeMetrics)
        return true
    })
    return out, nil
}
```

---

## MongoDB Admin Commands

```go
// Replica set status
var result bson.M
err := client.Database("admin").RunCommand(ctx, bson.D{{"replSetGetStatus", 1}}).Decode(&result)

// Current operations
var currentOp bson.M
err := client.Database("admin").RunCommand(ctx, bson.D{
    {"currentOp", 1},
    {"active", true},
    {"secs_running", bson.D{{"$gt", minDurationSecs}}},
}).Decode(&currentOp)

// Server status
var serverStatus bson.M
err := client.Database("admin").RunCommand(ctx, bson.D{{"serverStatus", 1}}).Decode(&serverStatus)

// Replica set config
var rsConfig bson.M
err := client.Database("admin").RunCommand(ctx, bson.D{{"replSetGetConfig", 1}}).Decode(&rsConfig)

// Index stats
cursor, err := client.Database(db).Collection(coll).Aggregate(ctx, mongo.Pipeline{
    {{"$indexStats", bson.D{}}},
})

// Kill operation
err := client.Database("admin").RunCommand(ctx, bson.D{
    {"killOp", 1},
    {"op", opid},
}).Err()
```

---

## Replication Lag Calculation

```go
// internal/collector/replication.go

func calcLagSeconds(primary, secondary bson.M) float64 {
    primaryOptime := extractOptime(primary)
    secondaryOptime := extractOptime(secondary)
    if primaryOptime.IsZero() || secondaryOptime.IsZero() {
        return -1
    }
    return primaryOptime.Sub(secondaryOptime).Seconds()
}

func extractOptime(member bson.M) time.Time {
    optime, ok := member["optimeDate"]
    if !ok {
        return time.Time{}
    }
    t, ok := optime.(primitive.DateTime)
    if !ok {
        return time.Time{}
    }
    return t.Time()
}
```

---

## Executor Guardrail Pattern

```go
// internal/executor/stepdown.go

type StepDownExecutor struct {
    collector collector.Collector
    cfg       config.ThresholdConfig
}

func (e *StepDownExecutor) Validate(ctx context.Context) error {
    status, err := e.collector.GetReplicaSetStatus(ctx)
    if err != nil {
        return fmt.Errorf("ERR_GUARDRAIL_COLLECTOR: %w", err)
    }

    healthyCount := 0
    for _, m := range status.Members {
        if m.Health == 1 {
            healthyCount++
        }
    }
    if healthyCount < (len(status.Members)/2 + 1) {
        return fmt.Errorf("ERR_GUARDRAIL_NO_MAJORITY: only %d/%d nodes healthy", healthyCount, len(status.Members))
    }

    for _, m := range status.Members {
        if m.Role == "SECONDARY" && m.LagSeconds > e.cfg.ReplicationLagCriticalSeconds {
            return fmt.Errorf("ERR_GUARDRAIL_HIGH_LAG: node %s lag %.1fs exceeds threshold %.1fs",
                m.Host, m.LagSeconds, e.cfg.ReplicationLagCriticalSeconds)
        }
    }
    return nil
}

func (e *StepDownExecutor) Execute(ctx context.Context, params StepDownParams) (*ExecutionResult, error) {
    if params.DryRun {
        return &ExecutionResult{
            DryRun:          true,
            ExpectedChanges: "Primary will step down, election will occur within 10-30 seconds",
        }, nil
    }

    if err := e.Validate(ctx); err != nil {
        return nil, err
    }

    // thực thi...
}
```

---

## Audit Middleware Pattern

```go
// api/middleware/audit.go

func AuditMiddleware(auditSvc audit.Service) echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            // Chỉ audit write methods
            if c.Request().Method == http.MethodGet {
                return next(c)
            }

            body, _ := io.ReadAll(c.Request().Body)
            c.Request().Body = io.NopCloser(bytes.NewBuffer(body))

            start := time.Now()
            err := next(c)

            auditSvc.Log(audit.Entry{
                Timestamp: start,
                Action:    c.Path(),
                Method:    c.Request().Method,
                Payload:   string(body),
                Status:    c.Response().Status,
                RequestID: c.Response().Header().Get(echo.HeaderXRequestID),
                Error:     errMsg(err),
            })

            return err
        }
    }
}
```

---

## Config Loading với Viper

```go
// internal/config/config.go

type Config struct {
    Server     ServerConfig  `mapstructure:"server"`
    MongoDB    MongoDBConfig `mapstructure:"mongodb"`
    Thresholds ThresholdConfig `mapstructure:"thresholds"`
}

func Load() *Config {
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath(".")
    viper.AddConfigPath("$HOME/.mongo-admin")

    viper.SetEnvPrefix("MONGO_ADMIN")
    viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    viper.AutomaticEnv()

    if err := viper.ReadInConfig(); err != nil {
        log.Fatalf("config error: %v", err)
    }

    var cfg Config
    if err := viper.Unmarshal(&cfg); err != nil {
        log.Fatalf("config unmarshal: %v", err)
    }
    return &cfg
}
```
