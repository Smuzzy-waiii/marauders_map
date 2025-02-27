package lab7

import (
	"github.com/gin-gonic/gin"
	"marauders_map/utils"
	"net/http"
)

const LAB_NUMBER = 7

type ReqBody struct {
	SRN      string `json:"srn" binding:"required"`
	KubeUrl  string `json:"kube_url" binding:"required"`
	NginxUrl string `json:"nginx_url" binding:"required"`
}

var step_messages = map[int]string{
	0: "Hit Enter to Test everything is working",
	1: "Create the namespace called <SRN>",
	2: "Create a pod named nginx-pod-<SRN> in the namespace <SRN>",
	3: "Delete the pod just created",
}

const FINAL_STEP_NUMBER = 3

func Lab7Init(rg *gin.RouterGroup) {
	rg.GET("/tunnels", GetTunnels)
	rg.POST("/start", Start)

	rg.POST("/step/0/check", CheckStep0_TestStep)
	rg.POST("/step/1/check", CheckStep1_createNamespace)
	rg.POST("/step/2/check", CheckStep2_createPodInNamespace)
	rg.POST("/step/3/check", CheckStep3_deletePodInNamespace)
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

	if !utils.CheckStepNotCompleted(c, LAB_NUMBER, CURRENT_STEP, req.SRN) {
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
