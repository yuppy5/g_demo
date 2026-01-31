// 此文件做demo展示可以删除!

package app

import (
	"github.com/gin-gonic/gin"
	"github.com/yuppy5/g_demo/internal/service/hello"
)

func HelloHandler(c *gin.Context) {
	// 调用 service 层函数
	resp := hello.Work(c)

	// 响应
	c.String(200, resp.Msg)
}
