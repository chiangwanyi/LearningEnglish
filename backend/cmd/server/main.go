// Command server 启动英语时态训练页的本地后端。
//
//	go run ./cmd/server                 # 默认 127.0.0.1:8787，记录在 backend/var/practice.json，题库在 ../data
//	go run ./cmd/server -addr :9090      # 换端口（想让手机同网访问就绑 0.0.0.0）
//	go run ./cmd/server -web ~/trainer   # 换前端目录
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tense-trainer/backend/internal/api"
	"tense-trainer/backend/internal/bank"
	"tense-trainer/backend/internal/config"
	"tense-trainer/backend/internal/service"
	"tense-trainer/backend/internal/store/filestore"
)

const version = "1.0.0"

func main() {
	cfg, err := config.Parse(os.Args[1:])
	if err != nil {
		os.Exit(2)
	}

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)

	data, err := bank.Load(cfg.BankDir)
	if err != nil {
		log.Error("题库加载失败", "dir", cfg.BankDir, "err", err)
		os.Exit(1)
	}
	log.Info("题库就绪", "dir", cfg.BankDir, "sentences", len(data.Sentences), "cells", len(data.Cells))

	st, err := filestore.Open(cfg.DataFile)
	if err != nil {
		log.Error("打开数据文件失败", "path", cfg.DataFile, "err", err)
		os.Exit(1)
	}
	log.Info("数据文件就绪", "path", st.Path())

	svc := service.NewPractice(st)
	handler := api.New(svc, data, log, version, cfg.WebDir, cfg.AllowedOrigin)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       60 * time.Second,
	}

	// 优雅退出：Ctrl+C / kill 时给在途请求 10 秒收尾。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("服务启动", "addr", cfg.Addr, "web", cfg.WebDir, "version", version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("监听失败", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Info("正在关闭…")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("关闭超时", "err", err)
	}
}
