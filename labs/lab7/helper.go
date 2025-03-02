package lab7

import (
	"fmt"
	"github.com/gin-gonic/gin"
	v1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
	"marauders_map/utils"
	"net/http"
	"strings"
)

func CreateKubeClientAndHandleError(c *gin.Context, kubeUrl string) (*kubernetes.Clientset, bool) {
	conn, err := utils.NewKubeConn(kubeUrl)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": err.Error(),
		})
		return nil, false
	}
	return conn, true
}

func EnsureNamespaceExists(c *gin.Context, client *kubernetes.Clientset, namespace string, currentStep int64, req *ReqBody) (success bool) {
	success, err := utils.DoesNamespaceExist(c, client, namespace)
	if err != nil {
		utils.CreateSubmitAttempt(c, LAB_NUMBER, currentStep, req.SRN, false, err.Error(), "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": err.Error(),
		})
		return false
	}
	if !success {
		err_message := fmt.Sprintf("Namespace %s does not exist", namespace)
		utils.CreateSubmitAttempt(c, LAB_NUMBER, currentStep, req.SRN, false, err_message, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": err_message,
		})
		return false
	}

	return true
}

func EnsureDeploymentExistsInNamespace(c *gin.Context, client *kubernetes.Clientset, deploymentName string, namespace string, currentStep int64, req *ReqBody) (success bool) {
	success, err := utils.DoesDeploymentExistInNamespace(c, client, namespace, deploymentName)
	if err != nil {
		utils.CreateSubmitAttempt(c, LAB_NUMBER, currentStep, req.SRN, false, err.Error(), "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": err.Error(),
		})
		return false
	}
	if !success {
		err_message := fmt.Sprintf("Deployment %s does not exist in namespace %s", deploymentName, namespace)
		utils.CreateSubmitAttempt(c, LAB_NUMBER, currentStep, req.SRN, false, err_message, "")
		c.JSON(http.StatusOK, gin.H{
			"status":  "CHECKFAILED",
			"message": err_message,
		})
		return false
	}
	return true
}

func GetDeploymentAndHandleErrors(c *gin.Context, client *kubernetes.Clientset, deploymentName string, namespace string, currentStep int64, req *ReqBody) (deploy *v1.Deployment, success bool) {
	deployment, err := utils.GetDeploymentInNamespace(c, client, namespace, deploymentName)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			err_message := fmt.Sprintf("Deployment %s does not exist in namespace %s", deploymentName, namespace)
			utils.CreateSubmitAttempt(c, LAB_NUMBER, currentStep, req.SRN, false, err_message, "")
			c.JSON(http.StatusOK, gin.H{
				"status":  "CHECKFAILED",
				"message": err_message,
			})
			return nil, false
		}
		utils.CreateSubmitAttempt(c, LAB_NUMBER, currentStep, req.SRN, false, err.Error(), "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": err.Error(),
		})
		return nil, false
	}

	if deployment == nil {
		utils.CreateSubmitAttempt(c, LAB_NUMBER, currentStep, req.SRN, false, "Deployment was nil", "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": "Deployment was nil",
		})
		return nil, false
	}

	return deployment, true
}

func GetPodAndHandleErrors(c *gin.Context, client *kubernetes.Clientset, podName string, namespace string, currentStep int64, req *ReqBody) (pod *corev1.Pod, success bool) {
	pod, err := utils.GetPodInNamespace(c, client, namespace, podName)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			err_message := fmt.Sprintf("Pod %s does not exist in namespace %s", podName, namespace)
			utils.CreateSubmitAttempt(c, LAB_NUMBER, currentStep, req.SRN, false, err_message, "")
			c.JSON(http.StatusOK, gin.H{
				"status":  "CHECKFAILED",
				"message": err_message,
			})
			return nil, false
		}
		utils.CreateSubmitAttempt(c, LAB_NUMBER, currentStep, req.SRN, false, err.Error(), "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": err.Error(),
		})
		return nil, false
	}

	if pod == nil {
		utils.CreateSubmitAttempt(c, LAB_NUMBER, currentStep, req.SRN, false, "Pod was nil", "")
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "CHECKFAILED",
			"message": "Pod was nil",
		})
		return nil, false
	}

	return pod, true
}
