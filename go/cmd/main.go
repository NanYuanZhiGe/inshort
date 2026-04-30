package main

import (
	"com.nyzg.inshort/internal/config"
	"com.nyzg.inshort/internal/logger"
	"com.nyzg.inshort/internal/web"
	"fmt"
	"github.com/gin-gonic/gin"
	"os"
)

func main() {
	logger.Init()
	cfg, err := config.GetConf()
	if err != nil {
		logger.Error("无法加载配置文件，无法启动程序")
		os.Exit(-1)
	}
	r := gin.Default()
	web.Init(r)
	err = r.Run(fmt.Sprintf(":%d", cfg.Application.Port))
	if err != nil {
		logger.Error("无法启动http服务", err)
	}
}
