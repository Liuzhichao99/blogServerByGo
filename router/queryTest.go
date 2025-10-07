package router // 声明当前文件属于 router 包，通常用于组织路由相关的代码

import (
	"server/api" // 引入本项目的 api 包，用于获取已经定义好的 API 处理器

	"github.com/gin-gonic/gin" // 引入 Gin 框架，用来定义 HTTP 路由和处理请求
)

// 定义一个空的结构体 QueryTestRouter，通常用于把路由初始化方法作为这个结构体的方法绑定
type QueryTestRouter struct {
	// 目前结构体内部没有字段，作为路由分组的接收者使用
}

// 为 QueryTestRouter 添加一个方法 InitQueryTestRouter，用于将查询测试相关的路由注册到传入的 Router 分组上
func (c *QueryTestRouter) InitQueryTestRouter(Router *gin.RouterGroup, PublicRouter *gin.RouterGroup, AdminRouter *gin.RouterGroup) {
	// Router 参数是一个 gin 的 RouterGroup，表示上级路由分组（比如 /api 或其他前缀）
	// 方法会在此基础上创建一个子分组来注册具体的路径
	// 在私有路由组下创建 feedback 子路由组
	// feedbackRouter := Router.Group("queryTest")
	// // 在公开路由组下创建 feedback 子路由组
	// feedbackPublicRouter := PublicRouter.Group("queryTest")
	// // 在管理员路由组下创建 feedback 子路由组
	// feedbackAdminRouter := AdminRouter.Group("queryTest")

	feedbackPublicRouter := PublicRouter.Group("queryTest") // 在传入的 RouterGroup 下创建子路由组，前缀为 /queryTest
	// 示例：如果上级 Router 的路径是 /api，那么该组的完整路径就是 /api/queryTest

	queryTestApi := api.ApiGroupApp.QueryTestApi // 从 api 包中获取已经初始化的 QueryTestApi 处理器集合
	// ApiGroupApp 通常是一个全局变量或单例，包含了按功能分组的 API 实例
	{
		// 在花括号中注册该分组下的具体路由和对应的处理函数
		// queryTestRouter.GET("test", queryTestApi.TestQuery)   // 注册 GET /queryTest/test 路由，处理函数是 TestQuery
		// queryTestRouter.POST("test2", queryTestApi.TestQuery2) // 注册 POST /queryTest/test2 路由，处理函数是 TestQuery2
		
	}
	{
		// 在花括号中注册该分组下的具体路由和对应的处理函数
		feedbackPublicRouter.GET("test/:id", queryTestApi.TestQuery)   // 注册例如 GET /queryTest/test/123, 路由，处理函数是 TestQuery,:id 是 Gin 的路径参数占位符
		feedbackPublicRouter.POST("test2", queryTestApi.TestQuery2) // 注册 POST /queryTest/test2 路由，处理函数是 TestQuery2
		feedbackPublicRouter.POST("test3", queryTestApi.TestQuery3) // 注册 GET /queryTest/test3 路由，处理函数是 TestQuery3
		feedbackPublicRouter.POST("test4", queryTestApi.TestQuery4) // 注册 GET /queryTest/test4 路由，处理函数是 TestQuery4
		feedbackPublicRouter.POST("test5", queryTestApi.TestQuery5) // 注册 GET /queryTest/test4 路由，处理函数是 TestQuery4
	}
	{
		// queryTestRouter.POST("test4", queryTestApi.TestQuery4) // 注册 GET /queryTest/test4 路由，处理函数是 TestQuery4
	}
}
