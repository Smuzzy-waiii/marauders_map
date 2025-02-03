package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"marauders_map/labs"
	"marauders_map/utils"
)

func main() {
	err := utils.InitDB()
	if err != nil {
		fmt.Printf("Init DB Error: %v\n", err)
		panic(err)
	}

	// Start the Web Server
	r := gin.New()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "alive!",
		})
	})

	// Lab 5 - Intro to Docker
	lab5_rg := r.Group("/lab/5")
	labs.Lab5Init(lab5_rg)

	r.Run()
}
