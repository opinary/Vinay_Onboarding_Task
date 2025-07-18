package main

import (
	"github.com/gin-gonic/gin"
	"proj/handler"
)

func main() {
	r := gin.Default()
	r.GET("/poll", handler.GetPolls)
	r.Run(":8081")
}
