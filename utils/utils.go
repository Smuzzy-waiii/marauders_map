package utils

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func BindMiddleware(c *gin.Context, obj interface{}) bool {
	err := c.Bind(obj)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   err.Error(),
			"message": "Something went wrong while parsing the request body. Please alert your nearest TA!",
		})
		return false
	}
	return true
}
