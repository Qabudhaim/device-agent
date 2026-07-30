package main

import (
	"net/http"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var startTime = time.Now()

func getHostname() string {
	h, err := os.Hostname()
	if err != nil {
		return "unknown"
	}

	return h
}

func getDeviceID() string {
	data, err := os.ReadFile("/sys/firmware/devicetree/base/serial-number")
	if err != nil {
		return "UNKNOWN"
	}

	return strings.TrimRight(string(data), "\x00\n")
}

func readMemInfo() map[string]string {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return map[string]string{
			"error": err.Error(),
		}
	}

	mem := make(map[string]string)

	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)

		if len(fields) >= 2 {
			mem[strings.TrimSuffix(fields[0], ":")] = fields[1]
		}
	}

	return mem
}

func readUptime() string {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return err.Error()
	}

	return strings.Fields(string(data))[0] + " seconds"
}

func getInterfaces() []string {
	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return []string{}
	}

	var interfaces []string

	for _, e := range entries {
		interfaces = append(interfaces, e.Name())
	}

	return interfaces
}

func getStorage() map[string]string {
	data, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return map[string]string{
			"error": err.Error(),
		}
	}

	return map[string]string{
		"mounts": string(data),
	}
}

func main() {

	r := gin.Default()

	//
	// Service information
	//
	r.GET("/", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{
			"service":     "device-agent",
			"status":      "running",
			"device_id":   getDeviceID(),
			"hostname":    getHostname(),
			"time":        time.Now().Format(time.RFC3339),
			"uptime":      time.Since(startTime).Round(time.Second).String(),
			"api_version": "v1",
		})
	})


	//
	// Health check
	//
	r.GET("/health", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{
			"healthy": true,
			"time":    time.Now().Format(time.RFC3339),
		})
	})


	//
	// System statistics
	//
	r.GET("/stats", func(c *gin.Context) {

		mem := readMemInfo()

		c.JSON(http.StatusOK, gin.H{

			"device_id": getDeviceID(),

			"uptime": readUptime(),

			"server_runtime":
				time.Since(startTime).String(),

			"memory": gin.H{
				"total_kb":     mem["MemTotal"],
				"free_kb":      mem["MemFree"],
				"available_kb": mem["MemAvailable"],
			},

			"go": gin.H{
				"version":    runtime.Version(),
				"goroutines": runtime.NumGoroutine(),
				"cpus":       runtime.NumCPU(),
			},

		})
	})


	//
	// System information
	//
	r.GET("/system", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{

			"hostname": getHostname(),

			"device_id": getDeviceID(),

			"os": "linux",

			"time": time.Now().Format(time.RFC3339),

		})
	})


	//
	// Network information
	//
	r.GET("/network", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{

			"interfaces": getInterfaces(),

		})
	})


	//
	// Storage information
	//
	r.GET("/storage", func(c *gin.Context) {

		c.JSON(http.StatusOK, getStorage())

	})


	//
	// Logs placeholder
	//
	r.GET("/logs", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{

			"message":
				"log endpoint not implemented",

		})
	})


	//
	// Device control
	//

	r.POST("/shutdown", func(c *gin.Context) {

		go func() {
			time.Sleep(time.Second)

			cmd := exec.Command("/sbin/poweroff")
			if err := cmd.Run(); err != nil {
				log.Printf("failed to power off: %v", err)
			}
		}()

		c.JSON(http.StatusOK, gin.H{
			"message": "shutdown requested",
		})
	})

	r.POST("/reboot", func(c *gin.Context) {

		go func() {
			time.Sleep(time.Second)

			cmd := exec.Command("/sbin/reboot")
			if err := cmd.Run(); err != nil {
				log.Printf("failed to reboot: %v", err)
			}
		}()

		c.JSON(http.StatusOK, gin.H{
			"message": "reboot requested",
		})
	})



	r.Run(":8080")
}
