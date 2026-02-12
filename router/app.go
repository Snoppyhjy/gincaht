/**
* @Auth:ShenZ
* @Description:
* @CreateDate:2022/06/14 11:57:55
 */
package router

import (
	"ginchat/docs"
	"ginchat/service"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Router() *gin.Engine {

	r := gin.Default()
	// CORS for frontend-backend separation
	r.Use(func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			origin = "*"
		}
		c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		c.Writer.Header().Set("Vary", "Origin")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Authorization, Accept, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})
	// 静态资源（用于上传文件访问）
	r.Static("/asset", "./asset")
	//swagger
	docs.SwaggerInfo.BasePath = ""
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	//API分组
	api := r.Group("/api")
	{
		//用户模块
		api.POST("/user/getUserList", service.GetUserList)
		api.POST("/user/createUser", service.CreateUser)
		api.POST("/user/deleteUser", service.DeleteUser)
		api.POST("/user/updateUser", service.UpdateUser)
		api.POST("/user/findUserByNameAndPwd", service.FindUserByNameAndPwd)
		api.POST("/user/searchFriends", service.SearchFriends)
		api.POST("/user/find", service.FindByID)
		//发送消息
		api.GET("/user/sendMsg", service.SendMsg)
		//发送消息
		api.GET("/user/sendUserMsg", service.SendUserMsg)
		//添加好友
		api.POST("/contact/addfriend", service.AddFriend)
		//上传文件
		api.POST("/attach/upload", service.Upload)
		//创建群
		api.POST("/contact/createCommunity", service.CreateCommunity)
		//群列表
		api.POST("/contact/loadcommunity", service.LoadCommunity)
		api.POST("/contact/joinGroup", service.JoinGroups)
		//心跳续命 不合适  因为Node  所以前端发过来的消息再receProc里面处理
		// r.POST("/user/heartbeat", service.Heartbeat)
		api.POST("/user/redisMsg", service.RedisMsg)
	}
	return r
}
