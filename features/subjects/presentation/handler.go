package presentation

import (
	"strconv"

	"Api_Flutter/features/subjects/domain"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	usecase domain.UseCase
}

func NewHandler(u domain.UseCase) Handler {
	return Handler{u}
}

// CREATE
func (h Handler) Create(c *gin.Context) {
	var subject domain.Subject

	if err := c.BindJSON(&subject); err != nil {
		c.JSON(400, gin.H{"error": "datos inválidos"})
		return
	}

	if subject.Name == "" || subject.Day == "" {
		c.JSON(400, gin.H{"error": "campos requeridos"})
		return
	}

	err := h.usecase.Create(&subject)
	if err != nil {
		c.JSON(500, gin.H{"error": "no se pudo guardar"})
		return
	}

	c.JSON(200, subject)
}

// READ
func (h Handler) GetAll(c *gin.Context) {
	userID, _ := strconv.Atoi(c.Query("user_id"))

	data, err := h.usecase.GetAll(uint(userID))
	if err != nil {
		c.JSON(500, gin.H{"error": "error al obtener"})
		return
	}

	c.JSON(200, data)
}

// UPDATE
func (h Handler) Update(c *gin.Context) {
	var subject domain.Subject

	if err := c.BindJSON(&subject); err != nil {
		c.JSON(400, gin.H{"error": "datos inválidos"})
		return
	}

	err := h.usecase.Update(&subject)
	if err != nil {
		c.JSON(500, gin.H{"error": "no se pudo actualizar"})
		return
	}

	c.JSON(200, subject)
}

// DELETE
func (h Handler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	err := h.usecase.Delete(uint(id))
	if err != nil {
		c.JSON(500, gin.H{"error": "no se pudo eliminar"})
		return
	}

	c.JSON(200, gin.H{"message": "eliminado"})
}
