/*
Lab 6 - Running Microservices using Docker
*/

package lab6

import (
	"context"
	"fmt"
	containertypes "github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/gin-gonic/gin"
	"marauders_map/utils"
	"net/http"
	"strings"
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
	3: "Build the rabbitmq image with my-rabbitmq as image name",
	4: "Run a container named rabbitmqcontainer with the my-rabbitmq image your just created",
}

const FINAL_STEP_NUMBER = 4

func Lab6Init(rg *gin.RouterGroup) {
	rg.GET("/tunnels", GetTunnels)
	rg.POST("/start", Start)

	rg.POST("/step/0/check", CheckStep0_TestStep)
	rg.POST("/step/1/check", CheckStep1_BuildMySQLImage)
	rg.POST("/step/2/check", CheckStep2_RunMySQLImage)
	rg.POST("/step/3/check", CheckStep3_BuildRabbitMQImage)
	rg.POST("/step/4/check", CheckStep4_RunRabbitMQContainer)
}

func GetTunnels(c *gin.Context) {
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
}

func Start(c *gin.Context) {
	req := ReqBody{}
	if !utils.BindMiddleware(c, &req) {
		return
	}

	var progress int64
	var success bool
	if progress, success = utils.GetUserProgressForLab(c, LAB_NUMBER, req.SRN); !success {
		return
	}

	if progress == FINAL_STEP_NUMBER {
		c.JSON(200, gin.H{
			"status":    "Success!",
			"next_step": -1,
			"message":   "Lab Finished!",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "Success!",
		"next_step": progress + 1,
		"message":   step_messages[int(progress+1)],
	})
}

func CheckStep0_TestStep(c *gin.Context) {
	// Hit Enter to Test everything is working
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
}
