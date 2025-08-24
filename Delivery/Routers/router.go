package routers

import (
	domain "wekil_ai/Domain/Interfaces"

	"github.com/gin-gonic/gin"
)


func Router(uc domain.IController) { 
	mainRouter := gin.Default()	
	mainRouter.POST("/refresh",uc.RefreshTokenHandler)
	mainRouter.Run()	
}