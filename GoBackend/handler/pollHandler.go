package handler

import (
	"net/http"
	"proj/service"

	"github.com/gin-gonic/gin"
)

var pollService *service.PollService

// Init initializes the handler with a configured PollService
func Init(ps *service.PollService) {
	pollService = ps
}

func GetPolls(c *gin.Context) {
	polls, err := pollService.FetchPolls()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, polls)
}
