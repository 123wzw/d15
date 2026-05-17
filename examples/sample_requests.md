# InfluxQL Proxy - 示例请求

## 基础信息

- **API Endpoint**: `POST http://localhost:8080/api/v1/query`
- **认证方式**: Header `X-API-Key`
- **演示API Key**: `demo-key-12345`

---

## 新增功能说明

### ✅ 功能 1: 查询结果缓存
- 使用 SHA256 哈希生成缓存键（基于租户ID + 查询）
- 支持 Redis 缓存，TTL 30秒（可配置）
- 无 Redis 时自动降级为内存缓存
- 响应中包含 `from_cache` 字段标识是否来自缓存

### ✅ 功能 2: 熔断保护
- InfluxDB 响应超时 2秒 自动触发熔断
- 连续 5次失败后进入 Open 状态
- Open 状态 30秒后进入 Half-Open 尝试恢复
- 熔断状态下返回 503 Service Unavailable
- 防止线程池耗尽，保护系统稳定性

---

## 示例 1: 简单聚合查询（带缓存）

**请求:**
```bash
curl -X POST http://localhost:8080/api/v1/query \
  -H "Content-Type: application/json" \
  -H "X-API-Key: demo-key-12345" \
  -d '{
    "sql": "SELECT mean(\"value\") FROM \"cpu_usage\" WHERE time > now() - 1h"
  }'
```

**响应:**
```json
{
  "success": true,
  "influxql": "SELECT mean(\"value\") FROM \"cpu_usage\" WHERE time > now() - 1h AND \"tenant_id\" = 'tenant-001'",
  "data": "{...query_result...}",
  "tenant_id": "tenant-001",
  "from_cache": false
}
```

**30秒内再次请求（命中缓存）:**
```json
{
  "success": true,
  "influxql": "SELECT mean(\"value\") FROM \"cpu_usage\" WHERE time > now() - 1h AND \"tenant_id\" = 'tenant-001'",
  "data": "{...query_result...}",
  "tenant_id": "tenant-001",
  "from_cache": true
}
```

---

## 示例 2: COUNT(DISTINCT) 嵌套聚合 (Bug修复验证)

**这是修复的核心功能！**

**请求:**
```bash
curl -X POST http://localhost:8080/api/v1/query \
  -H "Content-Type: application/json" \
  -H "X-API-Key: demo-key-12345" \
  -d '{
    "sql": "SELECT count(distinct(\"user_id\")) FROM \"cpu_usage\" WHERE time > now() - 1h GROUP BY time(1m)"
  }'
```

**转换前 (有Bug的版本):**
```sql
SELECT count(distinct("user_id")) FROM "cpu_usage" ...
```

**转换后 (修复的版本):**
```sql
SELECT COUNT(DISTINCT("user_id")) FROM "cpu_usage" WHERE time > now() - 1h AND "tenant_id" = 'tenant-001' GROUP BY time(1m)
```

**修复说明:**
- 将外部聚合函数 `count` 转换为大写 `COUNT`
- 将内部的 `distinct` 转换为大写 `DISTINCT`
- 确保符合 InfluxDB 的语法规范

---

## 示例 3: 熔断保护触发场景

当 InfluxDB 响应时间超过 2秒，或连续失败超过阈值时：

**响应 (503 Service Unavailable):**
```json
{
  "success": false,
  "influxql": "SELECT mean(\"value\") FROM \"cpu_usage\" ...",
  "error": "Service temporarily unavailable due to high latency - please try again later",
  "tenant_id": "tenant-001"
}
```

**熔断状态转换:**
1. **Closed (正常)**: 正常转发请求，统计失败次数
2. **Open (熔断)**: 直接返回 503，保护下游
3. **Half-Open (半开)**: 30秒后，尝试放行少量请求

---

## 示例 4: 健康检查与指标

**健康检查:**
```bash
curl http://localhost:8080/api/v1/health
```

**响应:**
```json
{
  "status": "healthy",
  "service": "influxql-proxy",
  "cache_enabled": true,
  "circuit_breaker_enabled": true,
  "circuit_breaker_state": "Closed",
  "circuit_breaker_failures": 0
}
```

**详细指标:**
```bash
curl http://localhost:8080/api/v1/metrics
```

**响应:**
```json
{
  "cache": {
    "enabled": true,
    "ttl_seconds": 30
  },
  "circuit_breaker": {
    "enabled": true,
    "state": "Closed",
    "failure_count": 0,
    "threshold": 5,
    "timeout_ms": 2000,
    "reset_timeout_ms": 30000
  }
}
```

---

## 支持的聚合函数列表

转换器支持以下聚合函数的 DISTINCT 嵌套:
- `COUNT(DISTINCT(...))`
- `SUM(DISTINCT(...))`
- `AVG(DISTINCT(...))`
- `MEAN(DISTINCT(...))`
- `MIN(DISTINCT(...))`
- `MAX(DISTINCT(...))`

---

## 配置项说明

### 缓存配置 (.env)
```env
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
CACHE_TTL_SECONDS=30
CACHE_ENABLED=true
```

### 熔断配置 (.env)
```env
CIRCUIT_BREAKER_TIMEOUT_MS=2000      # 超时时间(毫秒)
CIRCUIT_BREAKER_THRESHOLD=5           # 触发熔断的失败次数
CIRCUIT_BREAKER_RESET_TIMEOUT_MS=30000 # 重置等待时间(毫秒)
CIRCUIT_BREAKER_ENABLED=true          # 熔断开关
```
