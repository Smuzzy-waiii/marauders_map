package lab7

import (
	"fmt"
	"github.com/gin-gonic/gin"
	v1 "k8s.io/api/apps/v1"
	"k8s.io/client-go/kubernetes"
	"marauders_map/utils"
	"net/http"
)

func CheckStep7_checkUndoDeploymentDone(c *gin.Context) {
	const CURRENT_STEP = 7

	req := ReqBody{}
	if !utils.BindMiddleware(c, &req) {
		return
	}

	if !utils.CheckStepNotCompleted(c, LAB_NUMBER, CURRENT_STEP, req.SRN) {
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
			"status":  "CHECKFAILED",
			"message": err.Error(),
		})
		return
	}

	oldPods := 0
	newPods := 0
	newRunningPods := 0

	for _, pod := range podList.Items {
		if len(pod.Status.ContainerStatuses) == 0 {
			err_message := fmt.Sprintf("Pod %s has 0 containers. Please wait or check if something is wrong", pod.Name)
			utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
			c.JSON(http.StatusOK, gin.H{
				"status":  "CHECKFAILED",
				"message": err_message,
			})
			return
		}

		if pod.Spec.Containers[0].Image == "nginx" {
			if pod.Status.Phase == "Running" {
				newRunningPods++
			}
			newPods++
		} else if pod.Spec.Containers[0].Image == "nginx:1.16" {
			oldPods++
		} else {
			msg := fmt.Sprintf("Pod %s has neither nginx or nginx:1.16 as its image", pod.Name)
			utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, msg, "")
			c.JSON(http.StatusOK, gin.H{
				"status":  "CHECKFAILED",
				"message": msg,
			})
			return
		}
	}

	if newRunningPods != 3 {
		msg := fmt.Sprintf("Deployment %s does not have 3 running pods with nginx as the image. Has %d new pods of which %d are running and has %d old pods. Please wait if your just did the undo", deploymentName, newPods, newRunningPods, oldPods)
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, msg, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": msg,
		})
		return
	}

	if oldPods != 0 {
		msg := fmt.Sprintf("There are still some old pods with nginx as the image", deploymentName)
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, msg, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": msg,
		})
		return
	}

	podName := req.SRN
	success, err = utils.CheckRevisionNum(c, client, utils.KubeNameSpacefromSRN(req.SRN), podName)
	if err != nil {
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err.Error(), "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": err.Error(),
		})
		return
	}
	if !success {
		err_message := fmt.Sprintf("Deployment %s has only 1 revision. Did you perform and undo the rolling update?", podName, utils.KubeNameSpacefromSRN(req.SRN))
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
