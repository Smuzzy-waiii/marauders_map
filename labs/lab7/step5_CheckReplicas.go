package lab7

import (
	"fmt"
	"marauders_map/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CheckStep5_CheckReplicas(c *gin.Context) {
	const CURRENT_STEP = 5

	req := ReqBody{}
	if !utils.BindMiddleware(c, &req) {
		return
	}

	if !utils.CheckStepNotCompleted(c, LAB_NUMBER, CURRENT_STEP, req.SRN) {
		return
	}
	// podname contains the srn prefix and followed by "-" and other characters so we have to get the count of number of pods with the srn prefix
	podName := req.SRN

	success, err := utils.DoReplicasExist(c, utils.KubeNameSpacefromSRN(req.SRN), podName, req.KubeUrl)
	if err != nil {
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err.Error(), "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": err.Error(),
		})
		return
	}
	if !success {
		err_message := fmt.Sprintf("Pod %s does not seem to have 3 replicas", podName)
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
