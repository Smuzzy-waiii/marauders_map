package lab6

import (
	"context"
	"fmt"
	"github.com/docker/docker/client"
	"github.com/gin-gonic/gin"
	"marauders_map/utils"
	"net/http"
)

func CheckStep3_BuildRabbitMQImage(c *gin.Context) {
	// Build the rabbitmq image with my-rabbitmq as image name
	const CURRENT_STEP = 3

	req := ReqBody{}
	if !utils.BindMiddleware(c, &req) {
		return
	}

	if !utils.CheckRightStepBasedOnProgress(c, LAB_NUMBER, CURRENT_STEP, req.SRN) {
		return
	}

	//=========LAB BUSINESS LOGIC START==========
	var cli *client.Client
	var ctx context.Context
	var success bool
	if cli, ctx, success = utils.NewDockerConn(c, req.DockerUrl); !success {
		return
	}
	defer cli.Close()

	expectedImageName := "my-rabbitmq:latest" //fmt.Sprintf("%s:%s", strings.ToLower(req.SRN), "latest")
	var imageExists bool
	if imageExists, success = utils.CheckImageExists(c, expectedImageName, cli, ctx); !success {
		return
	}

	if !imageExists {
		err_message := fmt.Sprintf("No image found with tag %s", expectedImageName)
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": err_message,
		})
		return
	}

	var isRightImage bool
	if isRightImage, success = utils.CheckImageHistoryContains(c, "rabbitmq-server", expectedImageName, cli, ctx); !success {
		return
	}

	if !isRightImage {
		err_message := fmt.Sprintf("Image found with tag %s but it does not seem to be a rabbitmq image. Are you sure you ran docker compose up in the rabbitmq directiory using the rabbitmq Dockerfile?", expectedImageName)
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": err_message,
		})
		return
	}

	var containsDefaultUsername bool
	if containsDefaultUsername, success = utils.CheckImageHistoryContains(c, "PES1UG22CSXXX", expectedImageName, cli, ctx); !success {
		return
	}

	if containsDefaultUsername {
		err_message := "You have created the rabbitmq image successfully but seem to have forgotten to edit the default rabbitmq user to be your own SRN in the Dockerfile. Please change the default user to be your SRN and rebuild the image."
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": err_message,
		})
		return
	}

	//=========LAB BUSINESS LOGIC STOP==========

	if !utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, true, "", "") {
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "Success!",
		"next_step": CURRENT_STEP + 1,
		"message":   step_messages[CURRENT_STEP+1],
	})
}
