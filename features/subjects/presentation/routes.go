package presentation

import (
	"Api_Flutter/features/subjects/data"
	"Api_Flutter/features/subjects/domain"

	"github.com/gin-gonic/gin"
)

func Routes(r *gin.Engine) {
	repo := data.NewRepository()
	usecase := domain.NewUseCase(repo)
	handler := NewHandler(usecase)

	r.POST("/subjects", handler.Create)
	r.GET("/subjects", handler.GetAll)
	r.PUT("/subjects", handler.Update)
	r.DELETE("/subjects/:id", handler.Delete)
}
