package lab7

import (
	"fmt"
	"github.com/gin-gonic/gin"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
	"marauders_map/utils"
	"net/http"
)

func CheckStep2_createPodInNamespace(c *gin.Context) {
	const CURRENT_STEP = 2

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

	podName := "nginx-pod-" + req.SRN
	var pod *corev1.Pod
	if pod, success = GetPodAndHandleErrors(c, client, podName, namespace, CURRENT_STEP, &req); !success {
		return
	}

	if pod.Status.Phase != corev1.PodRunning {
		err_message := fmt.Sprintf("Pod %s exists in namespace %s but it is not RUNNING. If you have just created the pod please wait. If pod is not achieving RUNNING state, debug it using kubectl describe and kubectl logs as shown in the lab document", podName, namespace)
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
