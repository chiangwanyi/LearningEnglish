// Package config 负责后端运行参数。
package config

import (
	"flag"
	"os"
	"path/filepath"
	"time"
)

// Config 是进程启动参数，全部可用命令行覆盖。
type Config struct {
	Addr          string // 监听地址
	DataFile      string // 练习记录 JSON 落盘路径
	BankDir       string // 题库目录（含 meta.json 与 sentences.csv）
	WebDir        string // 前端静态目录（含 index.html）
	AllowedOrigin string // CORS；file:// 打开页面时 Origin 为 null，默认放行 *
	ReadTimeout   time.Duration
	WriteTimeout  time.Duration
}

// Parse 解析命令行。默认值按「在 backend/ 目录下 go run ./cmd/server」设计：
// 数据落在 backend/var/，前端在上一级仓库根目录。
func Parse(args []string) (Config, error) {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	cfg := Config{}
	fs.StringVar(&cfg.Addr, "addr", envOr("TT_ADDR", "127.0.0.1:8787"), "监听地址，例如 :8787 或 127.0.0.1:8787")
	fs.StringVar(&cfg.DataFile, "data", envOr("TT_DATA", filepath.Join("var", "practice.json")), "练习记录文件路径")
	fs.StringVar(&cfg.BankDir, "bank", envOr("TT_BANK", filepath.Join("..", "data")), "题库目录（meta.json + sentences.csv）")
	fs.StringVar(&cfg.WebDir, "web", envOr("TT_WEB", ".."), "前端静态目录（含 index.html）")
	fs.StringVar(&cfg.AllowedOrigin, "cors", envOr("TT_CORS", "*"), "允许的 CORS Origin，* 表示不限制")
	fs.DurationVar(&cfg.ReadTimeout, "read-timeout", 10*time.Second, "读超时")
	fs.DurationVar(&cfg.WriteTimeout, "write-timeout", 20*time.Second, "写超时")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
