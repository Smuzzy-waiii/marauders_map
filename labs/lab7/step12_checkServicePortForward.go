package lab7

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"marauders_map/utils"
	"net/http"
	"strings"
)

func CheckStep12_checkServicePortForward(c *gin.Context) {
	const CURRENT_STEP = 12

	req := ReqBody{}
	if !utils.BindMiddleware(c, &req) {
		return
	}

	if !utils.CheckStepNotCompleted(c, LAB_NUMBER, CURRENT_STEP, req.SRN) {
		return
	}
	//===LAB LOGIC STARTS HERE===

	isNginx, err := utils.CheckNginxPage(req.NginxUrl)
	if err != nil {
		if strings.Contains(err.Error(), "failed to reach") {
			err_message := fmt.Sprintf("Unable to reach http://localhost:8080 Is kubectl port-forward running?")
			utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
			c.JSON(http.StatusOK, gin.H{
				"status":  "CHECKFAILED",
				"message": err_message,
			})
			return
		}

		if strings.Contains(err.Error(), "unexpected status code") {
			err_message := fmt.Sprintf("Non 200 status code recieved from http://localhost:8080 Error: %s", err.Error())
			utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
			c.JSON(http.StatusOK, gin.H{
				"status":  "CHECKFAILED",
				"message": err_message,
			})
			return
		}

		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err.Error(), "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": err.Error(),
		})
		return
	}

	if !isNginx {
		err_message := fmt.Sprintf("Able to get http://localhost:8080 but it does not seem to be a nginx page?")
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": err_message,
		})
		return
	}

	if !utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, true, "", "") {
		return
	}
	// c.JSON(http.StatusOK, gin.H{
	// 	"status":    "Success!",
	// 	"next_step": CURRENT_STEP + 1,
	// 	"message":   step_messages[CURRENT_STEP+1],
	// })
	c.JSON(http.StatusOK, gin.H{
		"status":    "Success!",
		"next_step": -1,
		"message":   "Lab Finished!",
	})
	return
}
