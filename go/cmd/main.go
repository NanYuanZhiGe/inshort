package main

import (
	"com.nyzg.inshort/internal/config"
	"com.nyzg.inshort/internal/constant"
	"com.nyzg.inshort/internal/db"
	"com.nyzg.inshort/internal/logger"
	"com.nyzg.inshort/internal/web"
	"fmt"
	"github.com/gin-gonic/gin"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	//----------初始化--------------
	logger.Init()    //初始化logger
	err := db.Init() //初始化数据库
	if err != nil {
		fmt.Println("无法加载数据库：", err)
		os.Exit(constant.DB_ERROR)
	}
	cfg, err := config.GetConf()
	if err != nil {
		fmt.Println("无法加载配置文件，无法启动程序")
		os.Exit(constant.FILE_ERROR)
	}
	//----------监听信号---------------
	quit := make(chan os.Signal, 1)
	internalErr := make(chan int, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		if cfg.Gin.Release == "release" {
			gin.SetMode(gin.ReleaseMode)
		}
		r := gin.Default()
		web.Init(r)
		err = r.Run(fmt.Sprintf(":%d", cfg.Gin.Port))
		if err != nil {
			logger.Error("无法启动http服务", err)
			internalErr <- constant.NETWORK_ERROR
		}
	}()
	//处理监听信号
	select {
	case <-quit:
		fmt.Println("系统正常退出")
	case code := <-internalErr:
		fmt.Println("系统内部错误退出，错误码：", code)
	}
	//-------------释放资源--------------
	db.CloseDB()
}
