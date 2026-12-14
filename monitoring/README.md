# 监控栈（可选）

给「企业站点导航」配套的一整套 Prometheus 监控，**完全独立于此仓库的主 compose**，不启动就不影响项目运行。

```
┌─────────────┐   /metrics    ┌────────────┐
│  navigator  │◀──────────────│ Prometheus │──▶ Alertmanager ──▶ 通知渠道
│  :9898      │               │   :9090    │
└─────────────┘               └─────┬──────┘
        ▲                           │
        │ HTTP 探测                 │ 数据源
┌───────┴────────┐            ┌─────▼──────┐
│    blackbox    │───────────▶│  Grafana   │
│    :9115       │            │   :3300    │
└────────────────┘            └────────────┘
```

## 快速开始

```bash
cd monitoring
cp .env.example .env          # 按需修改端口与密码
docker compose up -d
```

| 服务 | 地址 | 说明 |
|---|---|---|
| Grafana | http://localhost:3300 | 默认 `admin / admin`，首次登录建议改掉 |
| Prometheus | http://localhost:9090 | 指标查询与 Targets 状态 |
| Alertmanager | http://localhost:9093 | 告警分组与静默 |
| Blackbox | http://localhost:9115 | 探针调试 |

停止：`docker compose down`（数据保留在 `monitoring/data/`，删除目录即清空历史）。

## 抓的是哪些目标

Prometheus 通过 `host.docker.internal:9898` 访问宿主机上的 navigator，与项目容器解耦 —— 项目用 `docker compose up`、`docker run` 还是 systemd 启动，监控侧都不用改。

| job | 内容 |
|---|---|
| `navigator` | 应用指标：请求数、耗时、内存、goroutine、站点数、DB 连接 |
| `navigator-probe` | HTTP 探针：`/health`、`/`、`/login` 的可用性与响应耗时 |
| `prometheus` / `alertmanager` | 监控系统自监控 |

应用侧指标由项目内的 `internal/metrics` 包输出到 `/metrics`（Prometheus 文本格式，免鉴权、只读）。不想暴露时设置环境变量 `METRICS_ENABLED=false` 即可关闭。

指标维度使用**路由模板**（如 `/api/v1/sites/:id`），不会因路径参数导致 series 数量失控。

## 告警规则

`prometheus/rules/navigator.yml`：

| 告警 | 级别 | 条件 |
|---|---|---|
| `NavigatorDown` | critical | 健康检查连续 2 分钟失败 |
| `NavigatorHomepageBroken` | critical | 健康检查正常但首页探测失败 3 分钟 |
| `NavigatorHighErrorRate` | critical | 5xx 占比 > 5%，持续 5 分钟 |
| `NavigatorSlowResponse` | warning | 页面响应 > 1.5s |
| `NavigatorHighLatency` | warning | 接口平均耗时 > 0.8s |
| `NavigatorMemoryHigh` | warning | 堆内存 > 300MB，持续 10 分钟 |
| `NavigatorGoroutineLeak` | warning | goroutine > 300，持续 15 分钟 |
| `NavigatorDatabaseBusy` | warning | SQLite 连接等待频繁 |
| `NavigatorNoTraffic` | warning | 服务在线但 30 分钟零请求 |
| `NavigatorMetricsMissing` | warning | `/metrics` 无数据 5 分钟 |

`prometheus/rules/recording.yml` 预聚合了 QPS、错误率、平均延迟、各端点耗时，看板与告警直接引用，避免重复写复杂表达式。

## 接通知渠道

默认只记录在 Alertmanager 内，不外发。要接企业微信 / 钉钉 / 邮件，编辑 `alertmanager/alertmanager.yml` 的 `receivers`，取消对应注释并填入地址，然后：

```bash
docker compose restart alertmanager
```

## 常见问题

**`monitoring/` 会不会影响项目？**
不会。它有独立的 compose、网络（`navigator-monitoring`）和数据目录，主项目的 `docker-compose.yml` 没有任何改动。

**Grafana 起来后看板是空的**
先看 Prometheus 的 Targets（`/targets`）里 `navigator` 是否为 `UP`。如果是 `DOWN`，多半是宿主机 9898 不通，或 Linux 上缺少 `host.docker.internal` 映射（compose 已加 `host-gateway`，Docker 版本过低需升级）。

**端口 3000 被占用**
Grafana 默认映射到 3300，改 `.env` 的 `GRAFANA_PORT` 即可。9090 / 9093 / 9115 冲突同理。

**换看板文件后界面没变**
Grafana 每 30 秒扫描一次 provisioning 目录，等一会儿或重启 `nav-grafana`。注意看板不要挂在 `/var/lib/grafana` 的子目录下 —— data 卷会把它覆盖掉，这里用的是 `/etc/grafana/dashboards`。

**改规则如何生效**
Prometheus 已启用热加载：`curl -X POST http://localhost:9090/-/reload`。只有改 `docker-compose.yml` 或 `alertmanager.yml` 才需要 `docker compose up -d`。

**PromQL 里不能写 `#` 注释**
会直接让规则解析失败。注释要放在 YAML 层（行首、表达式之外）。

**没有 5xx 时错误率面板 No data**
表达式分子为空会导致整条查询无结果，规则里已用 `or vector(0)` 兜底，自己写查询时注意同样处理。

## Linux 上的补充

宿主机资源监控需要 node-exporter，本栈未内置（Docker Desktop 下指标意义有限）。Linux 上可自行追加：

```yaml
  node-exporter:
    image: prom/node-exporter:v1.8.2
    pid: host
    volumes:
      - /proc:/host/proc:ro
      - /sys:/host/sys:ro
      - /:/rootfs:ro
    command:
      - --path.procfs=/host/proc
      - --path.sysfs=/host/sys
      - --collector.filesystem.mount-points-exclude=^/(sys|proc|dev|host|etc)($$|/)
    ports:
      - "9100:9100"
```

再在 `prometheus/prometheus.yml` 追加一个 job 指向 `node-exporter:9100`。
