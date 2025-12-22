package lab7

import (
	"fmt"
	v1 "k8s.io/api/apps/v1"
	"k8s.io/client-go/kubernetes"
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

	deploymentName := req.SRN
	var deployment *v1.Deployment
	if deployment, success = GetDeploymentAndHandleErrors(c, client, deploymentName, namespace, CURRENT_STEP, &req); !success {
		return
	}

	podList, err := utils.GetPodsFromDeployment(c, client, deployment)
	if err != nil {
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err.Error(), "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED-CONNECT",
			"message": fmt.Sprintf("Failed to connect to Kubernetes, Is you minikube running? error: %s", err.Error()),
		})
		return
	}

	totalPods := len(podList.Items)
	runningPods := 0
	for _, pod := range podList.Items {
		if pod.Status.Phase == "Running" {
			runningPods++
		}
	}

	if totalPods != 1 {
		err_message := fmt.Sprintf("Deployment %s has %d pods not 1", deploymentName, deployment.Status.Replicas)
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": err_message,
		})
		return
	}

	if runningPods != 1 {
		err_message := fmt.Sprintf("Deployment %s has 1 pod but it is not running. Please wait for your pod to achieve RUNNING state. If it is not achiveing running state debug the pod using the methods we have taught in lab", deploymentName)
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
	c.JSON(http.StatusOK, gin.H{
		"status":    "Success!",
		"next_step": CURRENT_STEP + 1,
		"message":   step_messages[CURRENT_STEP+1],
	})
	return
}
