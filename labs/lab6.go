/*
Lab 6 - Running Microservices using Docker
*/

package labs

import (
	"context"
	"fmt"
	containertypes "github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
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
	})

	rg.POST("/step/0/check", func(c *gin.Context) {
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
	})

	rg.POST("/step/1/check", func(c *gin.Context) {
		// Build the mysql database image with SRN as image name
		const CURRENT_STEP = 1

		req := ReqBody{}
		if !utils.BindMiddleware(c, &req) {
			return
		}

		if !utils.CheckStepNotCompleted(c, LAB_NUMBER, CURRENT_STEP, req.SRN) {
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

		images, err := cli.ImageList(ctx, image.ListOptions{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Error Getting Docker Images",
				"error":   err.Error(),
			})
			return
		}

		expectedImageName := fmt.Sprintf("%s:%s", strings.ToLower(req.SRN), "latest")
		imageWithSrnTagExists := false
		for _, image := range images {
			for _, tag := range image.RepoTags {
				if tag == expectedImageName {
					imageWithSrnTagExists = true
				}
			}
		}

		if !imageWithSrnTagExists {
			err_message := fmt.Sprintf("No image found with tag %s", expectedImageName)
			utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
			c.JSON(http.StatusOK, gin.H{
				"status":  "CHECKFAILED",
				"message": err_message,
			})
			return
		}

		history, err := cli.ImageHistory(context.Background(), expectedImageName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Error Getting Docker Image History",
				"error":   err.Error(),
			})
			return
		}

		isMySQLImage := false
		for _, entry := range history {
			if strings.Contains(entry.CreatedBy, "mysqld") {
				isMySQLImage = true
			}
		}
		if !isMySQLImage {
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

		//=========LAB BUSINESS LOGIC START==========
		var cli *client.Client
		var ctx context.Context
		var success bool
		if cli, ctx, success = utils.NewDockerConn(c, req.DockerUrl); !success {
			return
		}
		defer cli.Close()

		containers, err := cli.ContainerList(ctx, containertypes.ListOptions{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Error Getting Container List",
				"error":   err.Error(),
			})
			return
		}

		lowerCaseSRN := strings.ToLower(req.SRN)
		containerWithSRNNameExists := false
		containerWithSRNNameHasSRNImage := false
		for _, container := range containers {
			for _, name := range container.Names {
				if strings.ToLower(name) == "/"+lowerCaseSRN {
					containerWithSRNNameExists = true
					if container.Image == lowerCaseSRN {
						containerWithSRNNameHasSRNImage = true
					}
				}
			}
		}

		if !containerWithSRNNameExists {
			err_message := fmt.Sprintf("No Container with name %s found!", req.SRN)
			utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
			c.JSON(http.StatusOK, gin.H{
				"status":  "CHECKFAILED",
				"message": err_message,
			})
			return
		}

		if !containerWithSRNNameHasSRNImage {
			err_message := fmt.Sprintf("Container with name %s found, but it doesnt seem to be of image %s:latest", req.SRN, lowerCaseSRN)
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
	})
}
