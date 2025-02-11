package utils

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func BindMiddleware(c *gin.Context, obj interface{}) bool {
	err := c.BindJSON(obj)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   err.Error(),
			"message": "Something went wrong while parsing the request body. Please alert your nearest TA!",
		})
		return false
	}
	return true
}

func CheckStepNotCompleted(c *gin.Context, lab_num int64, step_num int64, srn string) bool {
	var last_completed_step int64
	var success bool
	if last_completed_step, success = GetUserProgressForLab(c, lab_num, srn); !success {
		//GetUserProgressForLab sends the http response
		return false
	}

	if last_completed_step >= step_num {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Step already completed",
		})
		return false
	}
	return true
}
