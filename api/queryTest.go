package api

import (
	"server/global"
	"server/model/request"
	"server/model/response"
	"strconv"

	// "server/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type QueryTestApi struct {

}

// 注册 GET /queryTest/test 路由，处理函数是 TestQuery
// 注册 POST /queryTest/test2 路由，处理函数是 TestQuery2
// 注册 POST /queryTest/test3 路由，处理函数是 TestQuery3
// 注册 POST /queryTest/test4 路由，处理函数是 TestQuery4

//通过id查询
func (q *QueryTestApi) TestQuery(c *gin.Context) {
	id := c.Param("id")
	intID, err1 := strconv.Atoi(id) // 转成 int
	if err1 != nil {
		global.Log.Error("Failed to get query test:", zap.Error(err1))
	}
	list,err  := queryTestService.QueryTest(intID)

	if err != nil {
		global.Log.Error("Failed to get query test:", zap.Error(err))
	}
	response.OkWithData(list, c)

	// response.OkWithMessage("TestQuery executed successfully", c)
}

//通过请求体查询
func (q *QueryTestApi) TestQuery2(c *gin.Context) {
	var req request.QueryTestRequest
	// 绑定请求体到 req
	err := c.ShouldBindJSON(&req)
	if err != nil {
		// 解析失败则返回错误信息
		response.FailWithMessage(err.Error(), c)
		return
	}

	list,err  := queryTestService.QueryTest2(req)

	if err != nil {
		global.Log.Error("Failed to get query test:", zap.Error(err))
	}
	response.OkWithData(list, c)
	
	// response.OkWithMessage("TestQuery executed successfully", c)
}

//新增
func (q *QueryTestApi) TestQuery3(c *gin.Context) {
	var req request.QueryTestRequest
	// 绑定请求体到 req
	err := c.ShouldBindJSON(&req)
	if err != nil {
		// 解析失败则返回错误信息
		response.FailWithMessage(err.Error(), c)
		return
	}

	list,err  := queryTestService.QueryTest3(req)

	if err != nil {
		global.Log.Error("Failed to get query test:", zap.Error(err))
	}
	response.OkWithData(list, c)
	
}

//修改
func (q *QueryTestApi) TestQuery4(c *gin.Context) {
	var req request.QueryTestRequest
	// 绑定请求体到 req
	err := c.ShouldBindJSON(&req)
	if err != nil {
		// 解析失败则返回错误信息
		response.FailWithMessage(err.Error(), c)
		return
	}

	if req.Id == nil {
		response.FailWithMessage("Id is required", c)
		return
	}

	if req.Name == "" {
		response.FailWithMessage("Name is required", c)
		return
	}

	list,err  := queryTestService.QueryTest4(req)

	if err != nil {
		global.Log.Error("Failed to get query test:", zap.Error(err))
	}
	response.OkWithData(list, c)
}

//删除

func (q *QueryTestApi) TestQuery5(c *gin.Context) {
	var req request.QueryTestRequest
	// 绑定请求体到 req
	err := c.ShouldBindJSON(&req)
	if err != nil {
		// 解析失败则返回错误信息
		response.FailWithMessage(err.Error(), c)
		return
	}

	if req.Id == nil && req.Name == "" {
		response.FailWithMessage("Id or Name is required", c)
		return
	}

	list,err  := queryTestService.QueryTest5(req)

	if err != nil {
		global.Log.Error("Failed to get query test:", zap.Error(err))
	}
	response.OkWithData(list, c)
}