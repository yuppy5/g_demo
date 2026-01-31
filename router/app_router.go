package router

import (
	"github.com/gin-gonic/gin"
	"github.com/yuppy5/g_demo/web/app"
)

// RegisterWebHandler 注册 web handler
func RegisterWebHandler(r *gin.Engine) {
	g := r.Group("")

	// 注册路由
	g.GET("/", app.HelloHandler)
}
