package lab7

import (
	"fmt"
	"github.com/gin-gonic/gin"
	v1 "k8s.io/api/apps/v1"
	"k8s.io/client-go/kubernetes"
	"marauders_map/utils"
	"net/http"
	"time"
)

func CheckStep10_checkDeletePod(c *gin.Context) {
	const CURRENT_STEP = 10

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

	deploymentName := "nginx-deployment-" + req.SRN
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

	totalPods := len(podList.Items)
	runningPods := 0
	runningPodCreationTimes := []time.Time{}
	for _, pod := range podList.Items {
		if pod.Status.Phase == "Running" {
			runningPods++
			runningPodCreationTimes = append(runningPodCreationTimes, pod.GetCreationTimestamp().Time)
		}
	}

	if totalPods != 2 {
		err_message := fmt.Sprintf("Deployment %s has only %d pods not 2", deploymentName, totalPods)
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": err_message,
		})
		return
	}

	if runningPods != 2 {
		err_message := fmt.Sprintf("Deployment %s has 2 pods but only %d of them are running. Please wait for your replicas to achieve RUNNING state. If they are not becomming ready debug the pods using the methos we have taught in lab", deploymentName, runningPods)
		utils.CreateSubmitAttempt(c, LAB_NUMBER, CURRENT_STEP, req.SRN, false, err_message, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": err_message,
		})
		return
	}

	newPodExists := false
	for _, i_time := range runningPodCreationTimes {
		for _, j_time := range runningPodCreationTimes {
			if j_time.Sub(i_time).Seconds() > 60 {
				newPodExists = true
			}
		}
	}

	if !newPodExists {
		err_message := "Cannot find a newly created pod. Make sure to delete the pod atleast 120 seconds after the old ones are created."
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
