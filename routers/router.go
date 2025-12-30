package routers

import (
	"net/http"
	"smaubp-go/configs"
	"smaubp-go/internal/handlers"
	"smaubp-go/internal/repositories"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization token"})
			c.Abort()
			return
		}
		// TODO: Validate token here
		c.Next()
	}
}

func SetupRouter() *gin.Engine {
	r := gin.Default()

	UserHandler := &handlers.UserHandler{DB: configs.GetDB(), Cfg: configs.GetConfig()}
	StudentHandler := &handlers.StudentHandler{
		DB:          configs.GetDB(),
		StudentRepo: repositories.NewStudentRepository(configs.GetDB()),
	}
	BatchHandler := &handlers.BatchHandler{
		DB:        configs.GetDB(),
		BatchRepo: repositories.NewBatchRepository(configs.GetDB()),
	}

	v1 := r.Group("/api/v1")
	{
		v1.POST("/login", UserHandler.Login)
		v1.POST("/register", UserHandler.Register)
		// v1.GET("/students", (&handlers.StudentHandler{DB: configs.GetDB()}).GetAllStudents)

		userGroup := v1.Group("/users")
		userGroup.Use(AuthMiddleware())
		{
			userGroup.GET("/profile", UserHandler.GetProfile)
			userGroup.PUT("/update", UserHandler.UpdateProfile)
		}

		studentGroup := v1.Group("/students")
		studentGroup.Use(AuthMiddleware())
		{
			studentGroup.POST("/", StudentHandler.GetStudentsDatatable)
			studentGroup.GET("/:id", StudentHandler.GetStudentByID)
			studentGroup.POST("/create", StudentHandler.CreateStudent)
			studentGroup.PUT("/update/:id", StudentHandler.UpdateStudent)
			studentGroup.DELETE("/delete/:id", StudentHandler.DeleteStudent)
		}

		batchGroup := v1.Group("/batches")
		batchGroup.Use(AuthMiddleware())
		{
			batchGroup.POST("/", BatchHandler.GetBatchDataTable)
			batchGroup.GET("/:id", BatchHandler.GetBatchByID)
			batchGroup.POST("/create", BatchHandler.CreateBatch)
			batchGroup.PUT("/update/:id", BatchHandler.UpdateBatch)
			batchGroup.DELETE("/delete/:id", BatchHandler.DeleteBatch)
		}

		schoolYear := v1.Group("/school-years")
		schoolYear.Use(AuthMiddleware())
		{
			schoolYear.POST("/", (&handlers.SchoolYearHandler{DB: configs.GetDB()}).GetAllSchoolYearsDataTable)
			schoolYear.GET("/:id", (&handlers.SchoolYearHandler{DB: configs.GetDB()}).GetSchoolYearByID)
			schoolYear.POST("/create", (&handlers.SchoolYearHandler{DB: configs.GetDB()}).CreateSchoolYear)
			schoolYear.PUT("/update/:id", (&handlers.SchoolYearHandler{DB: configs.GetDB()}).UpdateSchoolYear)
			schoolYear.DELETE("/delete/:id", (&handlers.SchoolYearHandler{DB: configs.GetDB()}).DeleteSchoolYear)
		}

	}

	return r
}
