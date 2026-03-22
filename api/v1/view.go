package v1

import (
	"cycle/api/resp"
	"cycle/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func registerView(r *gin.RouterGroup) {
	r.GET("/view", handleQueryView)
}

func handleQueryView(c *gin.Context) {
	path := c.Query("path")
	showSource := c.Query("show_source") == "true"
	result := service.GetService().QueryView(path, showSource)
	if result == nil {
		c.JSON(http.StatusNotFound, resp.Fail(404, "path not found"))
		return
	}
	c.JSON(http.StatusOK, resp.Success(result))
}
