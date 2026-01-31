package main

import (
	"github.com/yuppy5/g_demo/router"

	"github.com/yuppy5/g_log"
	"go.uber.org/zap"
)

func main() {
	// 配置 log
	g_log.Logger(nil).Info("Welcome {{ .projectName }}")

	// make server and register handler
	r := router.NewServer()
	router.RegisterApiHandler(r)
	router.RegisterWebHandler(r)

	// 启动服务
	if err := r.Run("0.0.0.0:8080"); err != nil {
		g_log.Logger(nil).Panic("panic", zap.Error(err))
	}
}
