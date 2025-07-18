package handler

import (
	"net/http"
	"proj/service"

	"github.com/gin-gonic/gin"
)

var pollService = service.NewPollService("http://localhost:8000", "super-secret-shared-token-123456")

func GetPolls(c *gin.Context) {
	response, err := pollService.FetchPolls()
	if err != nil {
		c.String(http.StatusInternalServerError, "Error fetching polls: %v", err)
		return
	}

	c.Data(http.StatusOK, "application/json", []byte(response))
}
