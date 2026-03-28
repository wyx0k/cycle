package v1

import (
	"cycle/api/resp"
	"cycle/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func registerSource(r *gin.RouterGroup) {
	g := r.Group("/source")
	g.POST("/data", handleUpdateSourceData)
	g.DELETE("/data", handleDeleteSourceData)
}

type updateSourceDataReq struct {
	Data any `json:"data"`
}

func handleUpdateSourceData(c *gin.Context) {
	path := c.Query("path")
	source := c.Query("source")
	temp := c.Query("temp") == "true"
	if path == "" || source == "" {
		c.JSON(http.StatusBadRequest, resp.Fail(400, "path and source are required"))
		return
	}
	var req updateSourceDataReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, resp.Fail(400, err.Error()))
		return
	}
	service.GetService().UpdateSourceData(path, source, req.Data, temp)
	c.JSON(http.StatusOK, resp.Success(nil))
}

func handleDeleteSourceData(c *gin.Context) {
	path := c.Query("path")
	source := c.Query("source")
	if path == "" || source == "" {
		c.JSON(http.StatusBadRequest, resp.Fail(400, "path and source are required"))
		return
	}
	service.GetService().DeleteSourceData(path, source)
	c.JSON(http.StatusOK, resp.Success(nil))
}
