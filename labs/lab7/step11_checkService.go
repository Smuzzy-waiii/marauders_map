package lab7

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"k8s.io/client-go/kubernetes"
	"marauders_map/utils"
	"net/http"
	"strings"
)

func CheckStep11_checkService(c *gin.Context) {
	const CURRENT_STEP = 11

	req := ReqBody{}
	if !utils.BindMiddleware(c, &req) {
		return
	}

	if !utils.CheckRightStepBasedOnProgress(c, LAB_NUMBER, CURRENT_STEP, req.SRN) {
		return
	}

	var client *kubernetes.Clientset
	var success bool
	if client, success = CreateKubeClientAndHandleError(c, req.KubeUrl); !success {
		return
	}
	//===LAB LOGIC STARTS HERE===

	namespace := utils.KubeNameSpacefromSRN(req.SRN)
	if !EnsureNamespaceExists(c, client, namespace, CURRENT_STEP, &req) {
		return
	}

	serviceName := "nginx-service-" + req.SRN
	service, err := utils.GetServiceInNamespace(c, client, namespace, serviceName)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			err_message := fmt.Sprintf("Service %s does not exist in namespace %s", serviceName, namespace)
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

	if service == nil {
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, "Service was nil", "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": "Service was nil",
		})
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
	return
}
