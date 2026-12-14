package handlers

import (
	"fmt"
	"strings"
	"time"

	"enterprise-site-navigator/internal/database"
	"enterprise-site-navigator/internal/metrics"
	"enterprise-site-navigator/internal/models"

	"github.com/gofiber/fiber/v2"
)

// GetPrometheusMetrics 输出 Prometheus 文本格式指标，供监控系统抓取。
// 该端点只读、不鉴权，便于 Prometheus 直接采集；如需关闭可用 METRICS_ENABLED=false。
func GetPrometheusMetrics(c *fiber.Ctx) error {
	registry := metrics.Default()
	var builder strings.Builder

	builder.WriteString(registry.Render())
	builder.WriteString(registry.RenderRuntime())

	// 业务侧统计：抓取时实时查询，频率通常为 15~30 秒一次，开销可忽略
	builder.WriteString("# HELP navigator_sites_total 站点总数\n")
	builder.WriteString("# TYPE navigator_sites_total gauge\n")

	if database.DB != nil {
		var sites, categories, activeSites int64

		database.DB.Model(&models.Site{}).Count(&sites)
		database.DB.Model(&models.Site{}).Where("is_active = ?", true).Count(&activeSites)
		database.DB.Model(&models.Category{}).Count(&categories)

		fmt.Fprintf(&builder, "navigator_sites_total %d\n", sites)

		builder.WriteString("# HELP navigator_sites_active 启用中的站点数\n")
		builder.WriteString("# TYPE navigator_sites_active gauge\n")
		fmt.Fprintf(&builder, "navigator_sites_active %d\n", activeSites)

		builder.WriteString("# HELP navigator_categories_total 分类总数\n")
		builder.WriteString("# TYPE navigator_categories_total gauge\n")
		fmt.Fprintf(&builder, "navigator_categories_total %d\n", categories)

		// 数据库连接池状态
		sqlDB, err := database.DB.DB()
		if err == nil {
			stats := sqlDB.Stats()

			builder.WriteString("# HELP navigator_db_open_connections 打开的数据库连接数\n")
			builder.WriteString("# TYPE navigator_db_open_connections gauge\n")
			fmt.Fprintf(&builder, "navigator_db_open_connections %d\n", stats.OpenConnections)

			builder.WriteString("# HELP navigator_db_in_use_connections 使用中的数据库连接数\n")
			builder.WriteString("# TYPE navigator_db_in_use_connections gauge\n")
			fmt.Fprintf(&builder, "navigator_db_in_use_connections %d\n", stats.InUse)

			builder.WriteString("# HELP navigator_db_wait_count 等待连接的累计次数\n")
			builder.WriteString("# TYPE navigator_db_wait_count counter\n")
			fmt.Fprintf(&builder, "navigator_db_wait_count %d\n", stats.WaitCount)
		}
	}

	builder.WriteString("# HELP navigator_scrape_timestamp_seconds 本次抓取时间戳\n")
	builder.WriteString("# TYPE navigator_scrape_timestamp_seconds gauge\n")
	fmt.Fprintf(&builder, "navigator_scrape_timestamp_seconds %d\n", time.Now().Unix())

	c.Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	c.Set("Cache-Control", "no-store")
	return c.SendString(builder.String())
}
