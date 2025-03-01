package api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"marauders_map/utils"
	"strconv"
)

func GetSubmissionsForLab(c *gin.Context) {
	query := c.Request.URL.Query()
	labNumS := query.Get("lab_num")
	if labNumS == "" {
		c.JSON(400, gin.H{
			"error":   "lab_num not provided",
			"message": "Please provide the lab number",
		})
		return
	}
	labNum, err := strconv.Atoi(labNumS)
	if err != nil {
		c.JSON(400, gin.H{
			"error":   "Invalid lab_num",
			"message": "Please provide a valid lab number",
		})
		return
	}

	afterIdS := query.Get("after")
	var afterId int
	if afterIdS == "" {
		afterId = 0
	} else {
		var err error
		afterId, err = strconv.Atoi(afterIdS)
		if err != nil {
			c.JSON(400, gin.H{
				"error":   "Invalid after",
				"message": "Please provide a valid after",
			})
			return
		}
	}

	lab, err := utils.GetSubmissionsForLab(c, int64(labNum), int64(afterId))
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		fmt.Println("Error occured in GetSubmissionsForLab: ", err)
		return
	}
	c.JSON(200, lab)
}
