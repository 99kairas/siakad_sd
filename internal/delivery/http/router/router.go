package router

import (
	"siakad_sd/internal/delivery/http/handler"
	"siakad_sd/internal/delivery/http/middleware"
	"siakad_sd/internal/repository/postgres"
	"siakad_sd/internal/usecase"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	userRepo := postgres.NewUserRepository(db)
	pegawaiRepo := postgres.NewPegawaiRepository(db)
	siswaRepo := postgres.NewSiswaRepository(db)

	userUsecase := usecase.NewUserUsecase(userRepo)
	pegawaiUsecase := usecase.NewPegawaiUsecase(pegawaiRepo)
	siswaUsecase := usecase.NewSiswaUsecase(siswaRepo)

	userHandler := handler.NewUserHandler(userUsecase)
	pegawaiHandler := handler.NewPegawaiHandler(pegawaiUsecase)
	siswaHandler := handler.NewSiswaHandler(siswaUsecase)

	public := r.Group("/siakad/api")
	{
		public.POST("/auth/register", userHandler.Register)
		public.POST("/auth/login", userHandler.Login)
	}

	protected := r.Group("/siakad/api")
	protected.Use(middleware.AuthMiddleware())
	{
		users := protected.Group("/users")
		{
			users.GET("", userHandler.GetAllUsers)
			users.GET("/:id", userHandler.GetUserByID)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
		}
		pegawai := protected.Group("/pegawai")
		{
			pegawai.POST("", pegawaiHandler.Create)
			pegawai.GET("", pegawaiHandler.GetAll)
			pegawai.GET("/:id", pegawaiHandler.GetByID)
			pegawai.PUT("/:id", pegawaiHandler.Update)
			pegawai.DELETE("/:id", pegawaiHandler.Delete)
		}
		siswa := protected.Group("/siswa")
		{
			siswa.POST("", siswaHandler.Create)
			siswa.GET("", siswaHandler.GetAll)
			siswa.GET("/:id", siswaHandler.GetByID)
			siswa.PUT("/:id", siswaHandler.Update)
			siswa.DELETE("/:id", siswaHandler.Delete)
		}
	}
}
