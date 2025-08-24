package domain

import "github.com/gin-gonic/gin"

type IController interface {
	RefreshTokenHandler(ctx *gin.Context)
}