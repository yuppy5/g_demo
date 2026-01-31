package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	response "github.com/yuppy5/g_response"

	"github.com/yuppy5/g_demo/router"

	"github.com/stretchr/testify/assert"
)

// TestInfo Info Handler 单测样例
func TestHello(t *testing.T) {
	// 新建server对象,并注册要测试的 handler
	r := router.NewServer()
	router.RegisterApiHandler(r)

	// 构造请求和返回结果
	req, _ := http.NewRequest("GET", "/api/v1/hello", nil)
	w := httptest.NewRecorder()

	// 模拟http服务处理请求
	r.ServeHTTP(w, req)

	// 解析返回结果
	var resp response.Response
	json.Unmarshal(w.Body.Bytes(), &resp)

	// 判断返回结果是否符合预期
	assert.Equal(t, w.Code, http.StatusOK)
}
