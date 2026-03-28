package v1

import (
	"net/http"

	"cycle/api/resp"
	"cycle/reactor"

	"github.com/gin-gonic/gin"
)

func registerAlert(r *gin.RouterGroup) {
	r.GET("/alerts", handleListAlerts)
}

func handleListAlerts(c *gin.Context) {
	ar := reactor.GetAlertReactor()
	if ar == nil {
		c.JSON(http.StatusOK, resp.Success([]any{}))
		return
	}
	c.JSON(http.StatusOK, resp.Success(ar.ActiveAlerts()))
}
