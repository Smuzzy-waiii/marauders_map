/*
Lab 5 - Intro to Docker
*/

package labs

import (
	"github.com/gin-gonic/gin"
	"marauders_map/utils"
	"net/http"
)

const LAB_NUMBER = 5

type ReqBody struct {
	SRN         string `json:"srn"`
	DockerUrl   string `json:"docker_url"`
	DBUrl       string `json:"db_url"`
	NotesAppUrl string `json:"notes_app_url"`
}

var step_messages = map[int]string{
	0: "Hit Enter to Test everything is working",
	1: "Build the image with SRN as image name",
}

func Lab5Init(rg *gin.RouterGroup) {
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

	rg.GET("/start", func(c *gin.Context) {
		req := ReqBody{}
		if !utils.BindMiddleware(c, &req) {
			return
		}

		var progress int64
		var success bool
		if progress, success = utils.GetUserProgressForLab(c, LAB_NUMBER, req.SRN); !success {
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"next_step": progress + 1,
			"message":   step_messages[int(progress+1)],
		})
	})

	rg.POST("/step/0/check", func(c *gin.Context) {
		const CURRENT_STEP = 0

		req := ReqBody{}
		if !utils.BindMiddleware(c, &req) {
			return
		}

		if !utils.CheckStepNotCompleted(c, LAB_NUMBER, CURRENT_STEP, req.SRN) {
			return
		}

		if !utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, true, "", "") {
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":    "Success!",
			"next_step": CURRENT_STEP + 1,
			"message":   step_messages[CURRENT_STEP+1],
		})
	})
}
