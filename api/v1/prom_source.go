package v1

import (
	"net/http"
	"strconv"

	"cycle/api/resp"
	"cycle/models"
	"cycle/service"

	"github.com/gin-gonic/gin"
)

func registerPromSource(r *gin.RouterGroup) {
	g := r.Group("/prom")

	g.GET("/sources", handleListPromSources)
	g.POST("/sources", handleCreatePromSource)
	g.PUT("/sources/:id", handleUpdatePromSource)
	g.DELETE("/sources/:id", handleDeletePromSource)

	g.GET("/rules", handleListPromRules)
	g.POST("/rules", handleCreatePromRule)
	g.PUT("/rules/:id", handleUpdatePromRule)
	g.DELETE("/rules/:id", handleDeletePromRule)
}

func handleListPromSources(c *gin.Context) {
	list, err := service.GetService().ListPromSources()
	if err != nil {
		c.JSON(http.StatusInternalServerError, resp.Fail(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, resp.Success(list))
}

func handleCreatePromSource(c *gin.Context) {
	var src models.PromSource
	if err := c.ShouldBindJSON(&src); err != nil {
		c.JSON(http.StatusBadRequest, resp.Fail(400, err.Error()))
		return
	}
	if err := service.GetService().CreatePromSource(&src); err != nil {
		c.JSON(http.StatusInternalServerError, resp.Fail(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, resp.Success(src))
}

func handleUpdatePromSource(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, resp.Fail(400, "invalid id"))
		return
	}
	var src models.PromSource
	if err := c.ShouldBindJSON(&src); err != nil {
		c.JSON(http.StatusBadRequest, resp.Fail(400, err.Error()))
		return
	}
	src.ID = uint(id)
	if err := service.GetService().UpdatePromSource(&src); err != nil {
		c.JSON(http.StatusInternalServerError, resp.Fail(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, resp.Success(src))
}

func handleDeletePromSource(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, resp.Fail(400, "invalid id"))
		return
	}
	if err := service.GetService().DeletePromSource(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, resp.Fail(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, resp.Success(nil))
}

func handleListPromRules(c *gin.Context) {
	list, err := service.GetService().ListPromRules()
	if err != nil {
		c.JSON(http.StatusInternalServerError, resp.Fail(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, resp.Success(list))
}

func handleCreatePromRule(c *gin.Context) {
	var r models.PromRule
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, resp.Fail(400, err.Error()))
		return
	}
	if err := service.GetService().CreatePromRule(&r); err != nil {
		c.JSON(http.StatusInternalServerError, resp.Fail(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, resp.Success(r))
}

func handleUpdatePromRule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, resp.Fail(400, "invalid id"))
		return
	}
	var r models.PromRule
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, resp.Fail(400, err.Error()))
		return
	}
	r.ID = uint(id)
	if err := service.GetService().UpdatePromRule(&r); err != nil {
		c.JSON(http.StatusInternalServerError, resp.Fail(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, resp.Success(r))
}

func handleDeletePromRule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, resp.Fail(400, "invalid id"))
		return
	}
	if err := service.GetService().DeletePromRule(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, resp.Fail(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, resp.Success(nil))
}
