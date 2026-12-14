package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"enterprise-site-navigator/config"
	"enterprise-site-navigator/internal/database"
)

func main() {
	// 定义命令行参数
	var (
		action     = flag.String("action", "", "操作类型: migrate, reset, backup, status, rollback")
		version    = flag.String("version", "", "迁移版本（用于rollback操作）")
		backupPath = flag.String("backup", "", "备份文件路径")
	)
	flag.Parse()

	// 加载配置
	config.LoadConfig()

	// 初始化数据库连接
	if err := database.InitDatabase(); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer database.CloseDatabase()

	// 根据操作类型执行相应功能
	switch *action {
	case "migrate":
		handleMigrate()
	case "reset":
		handleReset()
	case "backup":
		handleBackup(*backupPath)
	case "status":
		handleStatus()
	case "rollback":
		handleRollback(*version)
	case "stats":
		handleStats()
	default:
		printUsage()
	}
}

// printUsage 打印使用说明
func printUsage() {
	fmt.Println("企业站点导航服务 - 数据库管理工具")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  go run cmd/dbmanager/main.go -action=<操作类型> [选项]")
	fmt.Println()
	fmt.Println("操作类型:")
	fmt.Println("  migrate              运行数据库迁移")
	fmt.Println("  reset                重置数据库（仅开发环境）")
	fmt.Println("  backup -backup=<路径> 备份数据库到指定路径")
	fmt.Println("  status               显示迁移状态")
	fmt.Println("  rollback -version=<版本> 回滚指定迁移（仅开发环境）")
	fmt.Println("  stats                显示数据库统计信息")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  go run cmd/dbmanager/main.go -action=migrate")
	fmt.Println("  go run cmd/dbmanager/main.go -action=backup -backup=./backups/backup.db")
	fmt.Println("  go run cmd/dbmanager/main.go -action=rollback -version=002_add_indexes")
}

// handleMigrate 处理迁移操作
func handleMigrate() {
	fmt.Println("开始运行数据库迁移...")
	
	if err := database.RunMigrationsWithVersioning(); err != nil {
		log.Fatalf("迁移失败: %v", err)
	}
	
	fmt.Println("✅ 数据库迁移完成")
}

// handleReset 处理重置操作
func handleReset() {
	if !config.IsDevelopment() {
		log.Fatal("❌ 只能在开发环境重置数据库")
	}
	
	fmt.Println("⚠️  警告：即将重置数据库，所有数据将被删除！")
	fmt.Print("确认继续？(y/N): ")
	
	var confirm string
	fmt.Scanln(&confirm)
	
	if confirm != "y" && confirm != "Y" {
		fmt.Println("操作已取消")
		return
	}
	
	fmt.Println("开始重置数据库...")
	
	if err := database.ResetDatabase(); err != nil {
		log.Fatalf("重置失败: %v", err)
	}
	
	fmt.Println("✅ 数据库重置完成")
}

// handleBackup 处理备份操作
func handleBackup(backupPath string) {
	if backupPath == "" {
		// 生成默认备份路径
		timestamp := time.Now().Format("20060102_150405")
		backupPath = fmt.Sprintf("./backups/navigator_backup_%s.db", timestamp)
	}
	
	fmt.Printf("开始备份数据库到: %s\n", backupPath)
	
	if err := database.BackupDatabase(backupPath); err != nil {
		log.Fatalf("备份失败: %v", err)
	}
	
	// 显示备份文件信息
	if info, err := os.Stat(backupPath); err == nil {
		fmt.Printf("✅ 备份完成\n")
		fmt.Printf("   文件路径: %s\n", backupPath)
		fmt.Printf("   文件大小: %.2f KB\n", float64(info.Size())/1024)
		fmt.Printf("   创建时间: %s\n", info.ModTime().Format("2006-01-02 15:04:05"))
	}
}

// handleStatus 处理状态查询操作
func handleStatus() {
	fmt.Println("数据库迁移状态:")
	fmt.Println("================")
	
	migrations, err := database.GetMigrationStatus()
	if err != nil {
		log.Fatalf("获取迁移状态失败: %v", err)
	}
	
	if len(migrations) == 0 {
		fmt.Println("暂无迁移记录")
		return
	}
	
	fmt.Printf("%-20s %-10s %-20s %s\n", "版本", "状态", "应用时间", "描述")
	fmt.Println(strings.Repeat("-", 80))
	
	for _, migration := range migrations {
		status := "❌ 未应用"
		appliedTime := "-"
		
		if migration.Applied {
			status = "✅ 已应用"
			if migration.AppliedAt != nil {
				appliedTime = migration.AppliedAt.Format("2006-01-02 15:04")
			}
		}
		
		fmt.Printf("%-20s %-10s %-20s %s\n", 
			migration.Version, status, appliedTime, migration.Description)
	}
}

// handleRollback 处理回滚操作
func handleRollback(version string) {
	if !config.IsDevelopment() {
		log.Fatal("❌ 只能在开发环境回滚迁移")
	}
	
	if version == "" {
		log.Fatal("❌ 请指定要回滚的迁移版本")
	}
	
	fmt.Printf("⚠️  警告：即将回滚迁移 %s\n", version)
	fmt.Print("确认继续？(y/N): ")
	
	var confirm string
	fmt.Scanln(&confirm)
	
	if confirm != "y" && confirm != "Y" {
		fmt.Println("操作已取消")
		return
	}
	
	fmt.Printf("开始回滚迁移: %s\n", version)
	
	if err := database.RollbackMigration(version); err != nil {
		log.Fatalf("回滚失败: %v", err)
	}
	
	fmt.Println("✅ 迁移回滚完成")
}

// handleStats 处理统计信息查询
func handleStats() {
	fmt.Println("数据库统计信息:")
	fmt.Println("================")
	
	// 检查数据库健康状态
	if err := database.HealthCheck(); err != nil {
		fmt.Printf("❌ 数据库健康检查失败: %v\n", err)
		return
	}
	fmt.Println("✅ 数据库连接正常")
	
	// 获取统计信息
	stats, err := database.GetDatabaseStats()
	if err != nil {
		log.Fatalf("获取统计信息失败: %v", err)
	}
	
	fmt.Printf("\n📊 数据统计:\n")
	fmt.Printf("   站点总数: %d\n", stats.TotalSites)
	fmt.Printf("   活跃站点: %d\n", stats.ActiveSites)
	fmt.Printf("   分类总数: %d\n", stats.TotalCategories)
	fmt.Printf("   近24小时日志: %d\n", stats.RecentLogs)
	
	// 显示数据库文件信息
	dbPath := config.AppConfig.DatabasePath
	if info, err := os.Stat(dbPath); err == nil {
		fmt.Printf("\n💾 数据库文件:\n")
		fmt.Printf("   路径: %s\n", dbPath)
		fmt.Printf("   大小: %.2f KB\n", float64(info.Size())/1024)
		fmt.Printf("   修改时间: %s\n", info.ModTime().Format("2006-01-02 15:04:05"))
	}
}