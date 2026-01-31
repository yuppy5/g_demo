package router

import (
	"github.com/gin-gonic/gin"
	"github.com/yuppy5/g_plugin"
)

func NewServer() *gin.Engine {
	// 生成 gin实例
	r := gin.New()
	g_plugin.DemoPlugin(r)
	return r
}
