package presentation

import (
	"Api_Flutter/features/auth/domain"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	usecase domain.UseCase
}

func NewHandler(u domain.UseCase) Handler {
	return Handler{u}
}

// REGISTER
func (h Handler) Register(c *gin.Context) {
	var body struct {
		Name     string
		Email    string
		Password string
	}

	c.BindJSON(&body)

	err := h.usecase.Register(body.Name, body.Email, body.Password)

	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "ok"})
}

// 🔐 LOGIN (ESTO TE FALTA)
func (h Handler) Login(c *gin.Context) {
	var body struct {
		Email    string
		Password string
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "datos inválidos"})
		return
	}

	user, err := h.usecase.Login(body.Email, body.Password)

	if err != nil {
		c.JSON(401, gin.H{"error": "credenciales incorrectas"})
		return
	}

	c.JSON(200, gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	})
}
