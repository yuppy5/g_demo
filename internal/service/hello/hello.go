package hello

import (
	"github.com/gin-gonic/gin"
	response "github.com/yuppy5/g_response"
)

func Work(c *gin.Context) response.Response {
	return response.Response{
		Code: 0,
		Data: "hello",
		Msg:  "hello world!",
	}
}
