package router

import (
	"github.com/gin-gonic/gin"
	v1 "github.com/yuppy5/g_demo/api/v1"
)

// RegisterApiHandler 注册 api handler
func RegisterApiHandler(r *gin.Engine) {
	g := r.Group("/api/v1")

	g.GET("/hello", v1.HelloHandler)
}
