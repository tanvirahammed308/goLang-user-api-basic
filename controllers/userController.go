package controllers

import(
	"gin-user-api/services"
	"net/http"
	"strconv"

  "github.com/gin-gonic/gin"
)

func GetUsers(c *gin.Context){
	users:=services.GetAllUsers()
	c.JSON(http.StatusOK,gin.H{"success":true,"data":users})

}

func GetUserById(c *gin.Context){
	idStr:=c.Param("id")
	id,err:=strconv.Atoi(idStr)

	if err !=nil {
		c.JSON(http.StatusNotFound,gin.H{"error":"user not found"})
		return
	}

	user:=services.GetUserById(id)

	if user == nil {
		c.JSON(http.StatusNotFound,gin.H{"error":"user not found"})
		return
	}

	c.JSON(http.StatusOK,gin.H{"success":true,"data":user})

}