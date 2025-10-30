package routes

import (
	"gin-user-api/controllers"
	"github.com/gin-gonic/gin"
)

func UserRoutes(r *gin.Engine){
	user:=r.Group("/api/users")
	{
		user.GET("/",controllers.GetUsers)
		user.GET("/:id",controllers.GetUserById)
	}
}