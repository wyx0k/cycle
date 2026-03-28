package v1

import "github.com/gin-gonic/gin"

func Router(r *gin.RouterGroup) {
	registerSource(r)
	registerView(r)
	registerPromSource(r)
	registerAlert(r)
}
