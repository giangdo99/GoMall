package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func main() {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H {
			"message": "pong",
			"system": "GoMall v1.0",
			"status": "running",
		})
	})
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}