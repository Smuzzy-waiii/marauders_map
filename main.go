package main



import (
	"fmt"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/penglongli/gin-metrics/ginmetrics"
	"marauders_map/api"
	"marauders_map/labs/lab6"
	"marauders_map/labs/lab7"
	"marauders_map/utils"
)

func main() {
	err := utils.InitDB()
	if err != nil {
		fmt.Printf("Init DB Error: %v\n", err)
		panic(err)
	}

	// Start the Web Server
	r := gin.Default()

	// get global Monitor object
	m := ginmetrics.GetMonitor()
	// +optional set metric path, default /debug/metrics
	m.SetMetricPath("/metrics")
	m.Use(r)

	config := cors.DefaultConfig()
	//config.AllowOrigins = []string{"http://google.com"}
	// config.AllowOrigins = []string{"http://google.com", "http://facebook.com"}
	config.AllowAllOrigins = true
	r.Use(cors.New(config))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "alive!",
		})
	})

	// frontend data server
	r.GET("/api/submissions", api.GetSubmissionsForLab)

	// Lab 6 - Running Microservices using Docker
	lab6_rg := r.Group("/lab/6")
	lab6.Lab6Init(lab6_rg)

	// Lab 7 - Running K3s at home
	lab7_rg := r.Group("/lab/7")
	lab7.Lab7Init(lab7_rg)

	r.Run()
}
