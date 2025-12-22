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

func CheckStep4_RunRabbitMQContainer(c *gin.Context) {
	const CURRENT_STEP = 4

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

	containers, err := cli.ContainerList(ctx, containertypes.ListOptions{All: true})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Error Getting Container List",
			"error":   err.Error(),
		})
		return
	}

	expectedContainerName := "rabbitmqcontainer"
	expectedImageName := "my-rabbitmq"
	containerExists := false
	containerHasRightImage := false
	containerRunning := false
	for _, container := range containers {
		for _, name := range container.Names {
			if strings.ToLower(name) == "/"+expectedContainerName {
				containerExists = true
				if container.Image == expectedImageName {
					containerHasRightImage = true
				}
				if container.State == "running" {
					containerRunning = true
				}
			}
		}
	}

	if !containerExists {
		err_message := fmt.Sprintf("No Container with name %s found!", expectedContainerName)
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": err_message,
		})
		return
	}

	if !containerHasRightImage {
		err_message := fmt.Sprintf("Container with name %s found, but it doesnt seem to be of image %s:latest", expectedContainerName, expectedImageName)
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": err_message,
		})
		return
	}

	if !containerRunning {
		err_message := "Container Created but not running. Can you check logs to see if it has crashed?"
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
		"next_step": -1,
		"message":   "Lab Finished!",
	})
}
