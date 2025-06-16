package route

import (
	"entain/api/controller"
	"entain/repository"
	"entain/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewUserRouter(db *gorm.DB, group *gin.RouterGroup) {
	userRepository := repository.NewUserRepo()
	txRepository := repository.NewTransactionRepo()
	td := controller.UserController{
		UserService: service.NewUserService(userRepository, txRepository, db),
	}
	group.GET("/user/:userId/balance", td.GetUserBalance)
	group.POST("/user/:userId/transaction", td.UpdateUserBalance)
}
