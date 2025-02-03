package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.New()

	r.GET("/heath", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "alive!",
		})
	})

	lab5_rg := r.Group("/lab/5")
}
