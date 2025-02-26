package lab7

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"marauders_map/utils"
	"net/http"
)

func CheckStep2_createPodInNamespace(c *gin.Context) {
	const CURRENT_STEP = 2

	req := ReqBody{}
	if !utils.BindMiddleware(c, &req) {
		return
	}

	if !utils.CheckStepNotCompleted(c, LAB_NUMBER, CURRENT_STEP, req.SRN) {
		return
	}

	podName := "nginx-pod-" + req.SRN

	success, err := utils.DoesPodExistInNamespace(c, utils.KubeNameSpacefromSRN(req.SRN), podName, req.KubeUrl)
	if err != nil {
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err.Error(), "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": err.Error(),
		})
		return
	}
	if !success {
		err_message := fmt.Sprintf("Pod %s does not exist in namespace %s", podName, utils.KubeNameSpacefromSRN(req.SRN))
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
