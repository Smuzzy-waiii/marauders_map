/*
Lab 6 - Running Microservices using Docker
*/

package labs

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"marauders_map/utils"
	"net/http"
)

const LAB_NUMBER = 6

type ReqBody struct {
	SRN         string `json:"srn" binding:"required"`
	DockerUrl   string `json:"docker_url" binding:"required"`
	DBUrl       string `json:"db_url" binding:"required"`
	NotesAppUrl string `json:"notes_app_url" binding:"required"`
}

var step_messages = map[int]string{
	0: "Hit Enter to Test everything is working",
	1: "Build the mysql database image with SRN as image name",
	2: "Run a container named SRN with image named SRN of the mysql database",
}

const FINAL_STEP_NUMBER = 2

func Lab6Init(rg *gin.RouterGroup) {
	rg.GET("/tunnels", func(c *gin.Context) {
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

	rg.POST("/start", func(c *gin.Context) {
		req := ReqBody{}
		if !utils.BindMiddleware(c, &req) {
			return
		}
		fmt.Println(req)

		var progress int64
		var success bool
		if progress, success = utils.GetUserProgressForLab(c, LAB_NUMBER, req.SRN); !success {
			return
		}
		println(progress)

		if progress == FINAL_STEP_NUMBER {
			c.JSON(200, gin.H{
				"next_step": -1,
				"message":   "Lab Finished!",
			})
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

	rg.POST("/step/1/check", func(c *gin.Context) {
		const CURRENT_STEP = 1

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

	rg.POST("/step/2/check", func(c *gin.Context) {
		const CURRENT_STEP = 2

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
			"next_step": -1,
			"message":   "Lab Finished!",
		})
	})
}
