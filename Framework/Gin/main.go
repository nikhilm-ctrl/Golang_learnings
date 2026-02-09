package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.New() // no logger, no recovery (fair test)
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})
	r.Run(":8082")
	
}


