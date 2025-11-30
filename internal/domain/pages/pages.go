package pages

import (
	"github.com/gin-gonic/gin"
)

func RegisterPagesRoutes(router *gin.Engine) {
	router.LoadHTMLGlob("internal/domain/web/templates/*")
	pagesGroup := router.Group("/pages")
	pagesGroup.GET("/", TestSurveyPanel)

}
