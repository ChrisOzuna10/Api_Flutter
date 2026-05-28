package main

import (
	"Api_Flutter/config"

	authRoutes "Api_Flutter/features/auth/presentation"
	subjectRoutes "Api_Flutter/features/subjects/presentation"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	r := gin.Default()

	authRoutes.Routes(r)
	subjectRoutes.Routes(r)

	r.Run(":8080")
}
