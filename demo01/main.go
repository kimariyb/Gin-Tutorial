package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Hello, World!")

	// 创建一个Gin引擎
	r := gin.Default()

	// 定义一个路由
	r.GET("/", func(c *gin.Context) {
		c.String(200, "Hello, World!")
	})

	// 定义一个路由
	r.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, Gin!")
	})

	// 定义一个路由
	r.POST("/add", func(c *gin.Context) {
		c.String(200, "Add!")
	})

	// 启动服务器
	r.Run(":8080")
}
