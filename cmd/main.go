package main

import (
	"fmt"
	"os"
	// "rezafauzan/interview-OCBC/internal/di"
	"rezafauzan/interview-OCBC/internal/middleware"
	// "rezafauzan/interview-OCBC/internal/routers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "rezafauzan/interview-OCBC/docs"
)

// @title                       Interview OCBC Reza Fauzan
// @version                     1.0
// @description                 Interview OCBC Reza Fauzan Backend Restful API
// @host                        localhost:8888
// @BasePath                    /
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Type "Bearer" followed by a space and JWT value.
func main() {
	defer recover()
	godotenv.Load()

	router := gin.Default()
	// container, err := di.NewContainer()

	// if err != nil {
	// 	panic("Container Error : " + err.Error())
	// }

	router.Use(middleware.CORSMiddleware())

	router.Static("/assets", "./assets")

	router.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.Run(fmt.Sprintf(":%s", os.Getenv("PORT")))
}
