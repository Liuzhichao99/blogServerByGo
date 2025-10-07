package initialize

// 导入所需包：net/http 用于静态文件服务；server/* 为项目内部包；gin 和 session 中间件等
import (
	"net/http"
	"server/global"
	"server/middleware"
	"server/router"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// InitRouter 初始化并返回 gin 引擎实例
func InitRouter() *gin.Engine {
	// 设置 gin 的运行模式（debug / release / test），从全局配置读取
	gin.SetMode(global.Config.System.Env)
	// 创建默认的 gin 引擎（包含 Logger 和 Recovery 中间件）
	Router := gin.Default()
	// 使用自定义日志记录中间件和恢复中间件（带堆栈信息）
	Router.Use(middleware.GinLogger(), middleware.GinRecovery(true))
	// 使用基于 Cookie 的会话存储，SessionsSecret 作为加密密钥
	var store = cookie.NewStore([]byte(global.Config.System.SessionsSecret))
	// 将会话中间件挂载到 Router 上，session 名称为 "session"
	Router.Use(sessions.Sessions("session", store))
	// 将指定路径下的静态文件目录以文件系统方式暴露给客户端访问
	// 例如：如果 Upload.Path = "/uploads"，则客户端可通过 /uploads/* 访问对应文件
	Router.StaticFS(global.Config.Upload.Path, http.Dir(global.Config.Upload.Path))
	// 获取整个路由组实例（包含各子路由的初始化函数）
	routerGroup := router.RouterGroupApp

	// 创建公开路由组（不需要认证），使用统一的前缀
	publicGroup := Router.Group(global.Config.System.RouterPrefix)
	// 创建私有路由组（需要 JWT 认证），同样使用统一前缀
	privateGroup := Router.Group(global.Config.System.RouterPrefix)
	// 为私有路由组添加 JWT 验证中间件
	privateGroup.Use(middleware.JWTAuth())
	// 创建管理员路由组（需要 JWT + 管理员权限）
	adminGroup := Router.Group(global.Config.System.RouterPrefix)
	// 为管理员组添加 JWT 验证并且要求管理员权限中间件
	adminGroup.Use(middleware.JWTAuth()).Use(middleware.AdminAuth())
	{
		// 初始化基础路由（例如健康检查、静态信息等）到公开组
		routerGroup.InitBaseRouter(publicGroup)
	}
	{
		// 初始化用户、文章、评论、反馈等路由
		// 这些初始化函数会根据需要将路由注册到 private/public/admin 不同组
		routerGroup.InitUserRouter(privateGroup, publicGroup, adminGroup)
		routerGroup.InitArticleRouter(privateGroup, publicGroup, adminGroup)
		routerGroup.InitCommentRouter(privateGroup, publicGroup, adminGroup)
		routerGroup.InitFeedbackRouter(privateGroup, publicGroup, adminGroup)
		routerGroup.InitQueryTestRouter(privateGroup, publicGroup, adminGroup)
	}
	{
		// 初始化仅管理员可管理的路由（图片、广告、友链、网站设置、配置等）
		routerGroup.InitImageRouter(adminGroup)
		routerGroup.InitAdvertisementRouter(adminGroup, publicGroup)
		routerGroup.InitFriendLinkRouter(adminGroup, publicGroup)
		routerGroup.InitWebsiteRouter(adminGroup, publicGroup)
		routerGroup.InitConfigRouter(adminGroup)
	}

	// 返回已初始化并注册好所有路由的 gin 引擎
	return Router
}
