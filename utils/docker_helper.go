package utils

import (
	"context"
	"github.com/docker/docker/client"
	"github.com/gin-gonic/gin"
	"net/http"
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
