package lab7

import (
	"marauders_map/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CheckStep4_CreateDeployments(c *gin.Context) {
	const CURRENT_STEP = 4

	req := ReqBody{}
	if !utils.BindMiddleware(c, &req) {
		return
	}

	if !utils.CheckStepNotCompleted(c, LAB_NUMBER, CURRENT_STEP, req.SRN) {
		return
	}

	deploymentName := req.SRN
	// Hit Enter to Test everything is working
	success, err := utils.DoesDeploymentExistInNamespace(c, utils.KubeNameSpacefromSRN(req.SRN), deploymentName, req.KubeUrl)
	if err != nil {
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err.Error(), "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": err.Error(),
		})
		return
	}
	if !success {
		err_message := "Deployment does not exist"
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": err_message,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "Success!",
		"next_step": CURRENT_STEP + 1,
		"message":   step_messages[CURRENT_STEP+1],
	})
	return
}
