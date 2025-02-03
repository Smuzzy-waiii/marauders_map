package main

import "github.com/gin-gonic/gin"

type ReqBody struct {
	SRN         string `json:"srn"`
	DockerUrl   string `json:"docker_url"`
	DBUrl       string `json:"db_url"`
	NotesAppUrl string `json:"notes_app_url"`
}

func Lab1Init(rg *gin.RouterGroup) {
	rg.GET("/ngrok-urls", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"docker_url": gin.H{
				"port":     2375,
				"protocol": "http",
			},
			"db_url": gin.H{
				"port":     3306,
				"protocol": "tcp",
			},
			"notes_app_url": gin.H{
				"port":     8080,
				"protocol": "http",
			},
		})
	})

	rg.POST("/step/0/check", func(c *gin.Context) {

	})
}
