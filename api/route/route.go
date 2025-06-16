package route

import (
	_ "entain/docs"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

func Setup(db *gorm.DB, gin *gin.Engine) {
	publicRouter := gin.Group("")
	publicRouter.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	// All Public APIs
	NewHealthRouter(publicRouter)
	NewUserRouter(db, publicRouter)

	//protectedRouter := gin.Group("")

}
