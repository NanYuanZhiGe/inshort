package web

import (
	"com.nyzg.inshort/internal/logger"
	"github.com/gin-gonic/gin"
	"os"
	"sync"
)

var (
	iconOnce sync.Once
	iconByte []byte
)

func Init(r *gin.Engine) {
	//首页
	r.GET("/", func(c *gin.Context) {
		_, err := c.Writer.Write([]byte("<h1>Hello World</h1>"))
		if err != nil {
			logger.Error("无法返回首页html", err)
		}
	})
	//网站的图标
	r.GET("/favicon.ico", func(context *gin.Context) {
		iconOnce.Do(func() {
			data, err := os.ReadFile("static/favicon.ico")
			if err != nil {
				logger.Error("无法加载网站图标")
			}
			iconByte = data
			_, err = context.Writer.Write(iconByte)
			if err != nil {
				logger.Error("无法返回网站图标", err)
			}
		})
	})
}
