package presentation

import (
	"Api_Flutter/features/auth/data"
	"Api_Flutter/features/auth/domain"

	"github.com/gin-gonic/gin"
)

func Routes(r *gin.Engine) {
	repo := data.NewRepository()
	usecase := domain.NewUseCase(repo)
	handler := NewHandler(usecase)

	r.POST("/register", handler.Register)
	r.POST("/login", handler.Login)
}
