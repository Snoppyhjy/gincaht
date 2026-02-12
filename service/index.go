/**
* @Auth:ShenZ
* @Description:
* @CreateDate:2022/06/14 14:17:55
 */
package service

import (
	"ginchat/models"
	"strconv"

	//"text/template"

	"github.com/gin-gonic/gin"
)

// GetIndex
// @Tags 首页
// @Success 200 {string} welcome
// @Router /index [get]

func GetIndex(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "welcome !!  ",
	})
}

func ToRegister(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "welcome !!  ",
	})
}

func ToChat(c *gin.Context) {
	userId, _ := strconv.Atoi(c.Query("userId"))
	token := c.Query("token")
	user := models.UserBasic{}
	user.ID = uint(userId)
	user.Identity = token
	c.JSON(200, gin.H{
		"message": "welcome !!  ",
	})
}

func Chat(c *gin.Context) {
	models.Chat(c.Writer, c.Request)
}
