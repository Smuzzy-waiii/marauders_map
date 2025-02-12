package utils

import (
	"context"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

func NewDockerConn(c *gin.Context, dockerApiUrl string) (*client.Client, context.Context, bool) {
	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.WithHost(dockerApiUrl), client.WithAPIVersionNegotiation())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Error Creating Docker Client",
			"error":   err.Error(),
		})
		return nil, nil, false
	}

	return cli, ctx, true
}

func CheckImageExists(c *gin.Context, imageName string, cli *client.Client, ctx context.Context) (exists bool, success bool) {
	images, err := cli.ImageList(ctx, image.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Error Getting Docker Images",
			"error":   err.Error(),
		})
		return false, false
	}

	imageExists := false
	for _, image := range images {
		for _, tag := range image.RepoTags {
			if tag == imageName {
				imageExists = true
			}
		}
	}

	return imageExists, true
}

func CheckImageHistoryContains(c *gin.Context, substr string, imageName string, cli *client.Client, ctx context.Context) (contains bool, success bool) {
	history, err := cli.ImageHistory(ctx, imageName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Error Getting Docker Image History",
			"error":   err.Error(),
		})
		return false, false
	}

	isRightImage := false
	for _, entry := range history {
		if strings.Contains(entry.CreatedBy, substr) {
			isRightImage = true
		}
	}
	return isRightImage, true
}
