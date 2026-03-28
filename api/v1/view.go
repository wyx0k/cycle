package v1

import (
	"cycle/api/resp"
	"cycle/service"
	"cycle/view"
	"net/http"

	"github.com/gin-gonic/gin"
)

func registerView(r *gin.RouterGroup) {
	r.GET("/view", handleQueryView)
	r.GET("/view/version", handleViewVersion)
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

func handleViewVersion(c *gin.Context) {
	vt := view.GetView()
	c.JSON(http.StatusOK, resp.Success(gin.H{
		"data_version":   vt.DataVersion(),
		"struct_version": vt.StructVersion(),
	}))
}
