package main

import (
	"fmt"
	"travel-app-backend/configs"
	"travel-app-backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

func main(){
	configs.ConnectDB()

	r := gin.Default()

	r.GET("/", func(c *gin.Context){
		c.JSON(200, gin.H{
			"message" : "Travel app",
		})
	})
	r.POST("/test", func(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "test berhasil",
	})
})

	r.POST("/auth/register", handlers.Register)
	r.POST("/auth/login", handlers.Login)
	fmt.Println("REGISTER ROUTE LOADED")

	for _, route := range r.Routes() {
	fmt.Println(route.Method, route.Path)
}
	r.Run(":8000")
	
}