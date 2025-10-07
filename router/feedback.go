package router

// 导入项目内外部依赖：api 提供处理函数，gin 用于路由分组
import (
	"server/api"

	"github.com/gin-gonic/gin"
)

// FeedbackRouter 反馈路由的结构体占位（用于方法绑定）
type FeedbackRouter struct {
}

// InitFeedbackRouter 初始化反馈相关的路由
// Router: 私有路由组（需要登录）
// PublicRouter: 公开路由组（无需登录）
// AdminRouter: 管理员路由组（需管理员权限）
func (f *FeedbackRouter) InitFeedbackRouter(Router *gin.RouterGroup, PublicRouter *gin.RouterGroup, AdminRouter *gin.RouterGroup) {
	// 在私有路由组下创建 feedback 子路由组
	feedbackRouter := Router.Group("feedback")
	// 在公开路由组下创建 feedback 子路由组
	feedbackPublicRouter := PublicRouter.Group("feedback")
	// 在管理员路由组下创建 feedback 子路由组
	feedbackAdminRouter := AdminRouter.Group("feedback")

	// 获取反馈 API 的实例（包含具体处理函数）
	feedbackApi := api.ApiGroupApp.FeedbackApi
	{
		// 私有路由：创建反馈（POST /<prefix>/feedback/create）
		feedbackRouter.POST("create", feedbackApi.FeedbackCreate)
		// 私有路由：获取单条反馈信息（GET /<prefix>/feedback/info）
		feedbackRouter.GET("info", feedbackApi.FeedbackInfo)
	}
	{
		// 公开路由：获取最新反馈（GET /<prefix>/feedback/new）
		feedbackPublicRouter.GET("new", feedbackApi.FeedbackNew)
	}
	{
		// 管理员路由：删除反馈（DELETE /<prefix>/feedback/delete）
		feedbackAdminRouter.DELETE("delete", feedbackApi.FeedbackDelete)
		// 管理员路由：回复反馈（PUT /<prefix>/feedback/reply）
		feedbackAdminRouter.PUT("reply", feedbackApi.FeedbackReply)
		// 管理员路由：获取反馈列表（GET /<prefix>/feedback/list）
		feedbackAdminRouter.GET("list", feedbackApi.FeedbackList)
	}
}
