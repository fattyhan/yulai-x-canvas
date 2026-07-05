package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"yulai-canvas/backend/internal/config"
	"yulai-canvas/backend/internal/crawler"
	"yulai-canvas/backend/internal/database"
	"yulai-canvas/backend/internal/repository"
	"yulai-canvas/backend/internal/router"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg := config.Load()
	log.Info().Int("port", cfg.ServerPort).Msg("启动后端服务")

	// Init database
	if err := database.Init(cfg); err != nil {
		log.Fatal().Err(err).Msg("数据库初始化失败")
	}
	log.Info().Msg("数据库连接成功")

	// Auto migrate
	if err := database.AutoMigrate(); err != nil {
		log.Fatal().Err(err).Msg("数据库迁移失败")
	}
	log.Info().Msg("数据库迁移完成")

	// Crawl prompts on boot if enabled
	if cfg.CrawlOnBoot {
		promptRepo := repository.NewPromptRepo()
		empty, err := promptRepo.IsEmpty()
		if err == nil && empty {
			log.Info().Msg("提示词库为空，开始爬取...")
			promptCrawler := crawler.NewPromptCrawler()
			total, err := promptCrawler.Run()
			if err != nil {
				log.Warn().Err(err).Msg("爬取提示词部分失败")
			}
			log.Info().Int("total", total).Msg("爬取完成")
		} else if err == nil {
			log.Info().Msg("提示词库已有数据，跳过爬取")
		} else {
			log.Warn().Err(err).Msg("检查提示词库失败")
		}
	}

	// Setup router
	r := router.Setup(cfg)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%d", cfg.ServerPort)
		log.Info().Str("addr", addr).Msg("HTTP 服务已启动")
		if err := r.Run(addr); err != nil {
			log.Fatal().Err(err).Msg("HTTP 服务启动失败")
		}
	}()

	<-quit
	log.Info().Msg("服务正在关闭...")
}
