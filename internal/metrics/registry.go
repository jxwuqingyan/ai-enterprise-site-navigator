// Package metrics 提供轻量的 Prometheus 文本格式指标收集。
//
// 不引入 prometheus/client_golang，避免为一个只读端点增加数 MB 依赖：
// 这里只维护请求计数与延迟累加，指标维度用路由模板（如 /api/v1/sites/:id），
// 保证基数可控。
package metrics

import (
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type seriesKey struct {
	method string
	route  string
	status string
}

type routeKey struct {
	method string
	route  string
}

// Registry 请求指标注册表
type Registry struct {
	mu sync.Mutex

	requests map[seriesKey]uint64
	duration map[routeKey]float64 // 累计秒数
	count    map[routeKey]uint64

	inflight int64
	startAt  time.Time
}

var (
	defaultRegistry *Registry
	registryOnce    sync.Once
)

// Default 返回全局注册表
func Default() *Registry {
	registryOnce.Do(func() {
		defaultRegistry = &Registry{
			requests: make(map[seriesKey]uint64),
			duration: make(map[routeKey]float64),
			count:    make(map[routeKey]uint64),
			startAt:  time.Now(),
		}
	})
	return defaultRegistry
}

// IncInFlight 进入请求时调用
func (r *Registry) IncInFlight() {
	atomic.AddInt64(&r.inflight, 1)
}

// DecInFlight 请求结束时调用
func (r *Registry) DecInFlight() {
	atomic.AddInt64(&r.inflight, -1)
}

// Observe 记录一次请求
func (r *Registry) Observe(method, route string, status int, elapsed time.Duration) {
	if route == "" {
		route = "unknown"
	}

	sk := seriesKey{method: method, route: route, status: fmt.Sprintf("%d", status)}
	rk := routeKey{method: method, route: route}

	r.mu.Lock()
	r.requests[sk]++
	r.duration[rk] += elapsed.Seconds()
	r.count[rk]++
	r.mu.Unlock()
}

// Render 输出 Prometheus 文本格式
func (r *Registry) Render() string {
	var builder strings.Builder

	builder.WriteString("# HELP navigator_http_requests_total 按路由与状态码统计的请求数\n")
	builder.WriteString("# TYPE navigator_http_requests_total counter\n")

	r.mu.Lock()
	seriesKeys := make([]seriesKey, 0, len(r.requests))
	for key := range r.requests {
		seriesKeys = append(seriesKeys, key)
	}
	sort.Slice(seriesKeys, func(i, j int) bool {
		a, b := seriesKeys[i], seriesKeys[j]
		if a.route != b.route {
			return a.route < b.route
		}
		if a.method != b.method {
			return a.method < b.method
		}
		return a.status < b.status
	})
	for _, key := range seriesKeys {
		fmt.Fprintf(&builder,
			"navigator_http_requests_total{method=%q,route=%q,status=%q} %d\n",
			key.method, key.route, key.status, r.requests[key])
	}

	builder.WriteString("# HELP navigator_http_request_duration_seconds 请求耗时（累计秒数与次数）\n")
	builder.WriteString("# TYPE navigator_http_request_duration_seconds summary\n")

	routeKeys := make([]routeKey, 0, len(r.count))
	for key := range r.count {
		routeKeys = append(routeKeys, key)
	}
	sort.Slice(routeKeys, func(i, j int) bool {
		if routeKeys[i].route != routeKeys[j].route {
			return routeKeys[i].route < routeKeys[j].route
		}
		return routeKeys[i].method < routeKeys[j].method
	})
	for _, key := range routeKeys {
		fmt.Fprintf(&builder,
			"navigator_http_request_duration_seconds_sum{method=%q,route=%q} %f\n",
			key.method, key.route, r.duration[key])
		fmt.Fprintf(&builder,
			"navigator_http_request_duration_seconds_count{method=%q,route=%q} %d\n",
			key.method, key.route, r.count[key])
	}
	r.mu.Unlock()

	inflight := atomic.LoadInt64(&r.inflight)

	builder.WriteString("# HELP navigator_http_requests_in_flight 当前处理中的请求数\n")
	builder.WriteString("# TYPE navigator_http_requests_in_flight gauge\n")
	fmt.Fprintf(&builder, "navigator_http_requests_in_flight %d\n", inflight)

	builder.WriteString("# HELP navigator_process_uptime_seconds 进程运行时长\n")
	builder.WriteString("# TYPE navigator_process_uptime_seconds gauge\n")
	fmt.Fprintf(&builder, "navigator_process_uptime_seconds %f\n", time.Since(r.startAt).Seconds())

	builder.WriteString("# HELP navigator_goroutines 当前 goroutine 数\n")
	builder.WriteString("# TYPE navigator_goroutines gauge\n")
	fmt.Fprintf(&builder, "navigator_goroutines %d\n", runtime.NumGoroutine())

	return builder.String()
}

// RenderRuntime 补充 Go 运行时内存指标
func (r *Registry) RenderRuntime() string {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	var builder strings.Builder
	builder.WriteString("# HELP navigator_memory_alloc_bytes 已分配的堆内存字节数\n")
	builder.WriteString("# TYPE navigator_memory_alloc_bytes gauge\n")
	fmt.Fprintf(&builder, "navigator_memory_alloc_bytes %d\n", mem.Alloc)

	builder.WriteString("# HELP navigator_memory_sys_bytes 从操作系统获取的内存字节数\n")
	builder.WriteString("# TYPE navigator_memory_sys_bytes gauge\n")
	fmt.Fprintf(&builder, "navigator_memory_sys_bytes %d\n", mem.Sys)

	builder.WriteString("# HELP navigator_gc_count GC 执行次数\n")
	builder.WriteString("# TYPE navigator_gc_count counter\n")
	fmt.Fprintf(&builder, "navigator_gc_count %d\n", mem.NumGC)

	return builder.String()
}
