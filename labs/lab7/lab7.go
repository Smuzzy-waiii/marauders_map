package lab7

import (
	"marauders_map/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

const LAB_NUMBER = 7

type ReqBody struct {
	SRN      string `json:"srn" binding:"required"`
	KubeUrl  string `json:"kube_url" binding:"required"`
	NginxUrl string `json:"nginx_url" binding:"required"`
}

var step_messages = map[int]string{
	0:  "Hit Enter to Test everything is working",
	1:  "Create the namespace called <SRN>",
	2:  "Create a pod named nginx-pod-<SRN> in the namespace <SRN>",
	3:  "Delete the pod just created",
	4:  "Create a deployment named <SRN> in the namespace <SRN>",
	5:  "Scale Deployment <SRN> to 3 replicas",
	6:  "Change <SRN> Deployment image to nginx=1.16 ; Wait for Rolling Update to finish",
	7:  "Undo the Rolling Update you just did",
	8:  "Delete Deployment <SRN>",
	9:  "Created Deployment from YAML file named nginx-deployment-<SRN>",
	10: "Delete a pod in the <SRN> Deployment",
	11: "Create a Service from YAML file named nginx-service-<SRN>",
	12: "Port Forward the service you just created to localhost:8080 Make sure kubectl port-forward command is running when you check this step",
	13: "Delete Deployment from YAML file named nginx-deployment-<SRN>",
	14: "Delete Service from YAML file named nginx-service-<SRN>",
}

const FINAL_STEP_NUMBER = 14

func Lab7Init(rg *gin.RouterGroup) {
	rg.GET("/tunnels", GetTunnels)
	rg.POST("/start", Start)

	rg.POST("/step/0/check", CheckStep0_TestStep)
	rg.POST("/step/1/check", CheckStep1_createNamespace)
	rg.POST("/step/2/check", CheckStep2_createPodInNamespace)
	rg.POST("/step/3/check", CheckStep3_deletePodInNamespace)
	rg.POST("/step/4/check", CheckStep4_CreateDeployments)
	rg.POST("/step/5/check", CheckStep5_CheckReplicas)
	rg.POST("/step/6/check", CheckStep6_checkRollingUpdateDone)
	rg.POST("/step/7/check", CheckStep7_checkUndoDeploymentDone)
	rg.POST("/step/8/check", CheckStep8_checkDeleteDeployment)
	rg.POST("/step/9/check", CheckStep9_createDeploymentFromYAML)
	rg.POST("/step/10/check", CheckStep10_checkDeletePod)
	rg.POST("/step/11/check", CheckStep11_checkService)
	rg.POST("/step/12/check", CheckStep12_checkServicePortForward)
	rg.POST("/step/13/check", CheckStep13_checkDeleteDeploymentYAML)
	rg.POST("/step/14/check", CheckStep14_checkDeleteServiceYAML)
}

func GetTunnels(c *gin.Context) {
	c.JSON(200, gin.H{
		"kube_url": gin.H{
			"port":     23112,
			"protocol": "http",
		},
		"nginx_url": gin.H{
			"port":     8080,
			"protocol": "http",
		},
	})
}

func Start(c *gin.Context) {
	req := ReqBody{}
	if !utils.BindMiddleware(c, &req) {
		return
	}

	var progress int64
	var success bool
	if progress, success = utils.GetUserProgressForLab(c, LAB_NUMBER, req.SRN); !success {
		return
	}

	if progress == FINAL_STEP_NUMBER {
		c.JSON(200, gin.H{
			"status":    "Success!",
			"next_step": -1,
			"message":   "Lab Finished!",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "Success!",
		"next_step": progress + 1,
		"message":   step_messages[int(progress+1)],
	})
}

func CheckStep0_TestStep(c *gin.Context) {
	// Hit Enter to Test everything is working
	const CURRENT_STEP = 0

	req := ReqBody{}
	if !utils.BindMiddleware(c, &req) {
		return
	}

	if !utils.CheckRightStepBasedOnProgress(c, LAB_NUMBER, CURRENT_STEP, req.SRN) {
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
}
