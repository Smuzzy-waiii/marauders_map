package lab6

import (
	"context"
	"fmt"
	"github.com/docker/docker/client"
	"github.com/gin-gonic/gin"
	"marauders_map/utils"
	"net/http"
	"strings"
)

func CheckStep1_BuildMySQLImage(c *gin.Context) {
	// Build the mysql database image with SRN as image name
	const CURRENT_STEP = 1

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

	expectedImageName := fmt.Sprintf("%s:%s", strings.ToLower(req.SRN), "latest")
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
	if isRightImage, success = utils.CheckImageHistoryContains(c, "mysqld", expectedImageName, cli, ctx); !success {
		return
	}
	if !isRightImage {
		err_message := fmt.Sprintf("Image found with tag %s but it does not seem to be a mysql image. Are you sure you ran docker compose up in database directiory using the mysql Dockerfile?", expectedImageName)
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
