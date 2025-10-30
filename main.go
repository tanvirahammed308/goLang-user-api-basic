package main

import (
  "fmt"
  "gin-user-api/config"
  "gin-user-api/routes"
  
  "github.com/gin-gonic/gin")

func main() {

  // load env
  config.LoadEnv()
  app:=gin.Default()
  
  // register routes
  routes.UserRoutes(app)
  
  //get port
  port:=config.GetEnv("PORT","8080")
  appName:=config.GetEnv("APP_NAME","Gin app")
  fmt.Printf("%s running on port %s\n",appName,port)

  app.Run(":" + port)
}