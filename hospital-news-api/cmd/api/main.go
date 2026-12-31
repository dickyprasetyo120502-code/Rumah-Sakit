package main

import (
	"log"
	"net/http"
	"time"

	"hospital-news-api/config"
	"hospital-news-api/internal/article"
	"hospital-news-api/internal/auth"
	"hospital-news-api/internal/category"
	"hospital-news-api/internal/dashboard"
	"hospital-news-api/internal/doctor"
	"hospital-news-api/internal/hospital"
	"hospital-news-api/internal/middleware"
	"hospital-news-api/internal/poli"
	"hospital-news-api/internal/tag"
	"hospital-news-api/internal/user"
	"hospital-news-api/pkg/response"
	"hospital-news-api/pkg/storage"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func main() {
	env := config.LoadEnv()

	if env.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	var db *gorm.DB
	dbStatus := "disconnected"
	if env.DatabaseURL != "" {
		connectedDB, err := config.ConnectDatabase(env.DatabaseURL, env.AppEnv)
		if err != nil {
			log.Printf("Warning: database connection failed: %v", err)
		} else {
			db = connectedDB
			dbStatus = "connected"
			if err := db.AutoMigrate(
				&user.Role{},
				&user.User{},
				&category.Category{},
				&tag.Tag{},
				&article.Article{},
				&article.ArticleView{},
			); err != nil {
				log.Printf("Warning: core auto-migration: %v", err)
			}
			if err := db.AutoMigrate(
				&poli.Poli{},
				&doctor.Doctor{},
				&hospital.HospitalProfile{},
				&hospital.ContactMessage{},
				&hospital.Facility{},
			); err != nil {
				log.Printf("Warning: hospital/poli auto-migration failed: %v", err)
			} else {
				log.Println("Hospital & Poli auto-migration completed successfully")
			}
			seedInitialData(db)
		}
	} else {
		log.Println("Warning: DATABASE_URL is not set; starting without database connection")
	}

	router := gin.Default()
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.CORS())
	router.Use(middleware.RateLimiter(100, time.Minute))

	router.GET("/health", func(c *gin.Context) {
		currentDBStatus := dbStatus
		if db != nil {
			if sqlDB, err := db.DB(); err != nil || sqlDB.Ping() != nil {
				currentDBStatus = "disconnected"
			} else {
				currentDBStatus = "connected"
			}
		}

		response.Success(c, http.StatusOK, "Server is running", gin.H{
			"status":   "ok",
			"env":      env.AppEnv,
			"database": currentDBStatus,
		})
	})

	api := router.Group("/api")
	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, env.JWTSecret, env.JWTRefreshSecret)
	authHandler := auth.NewHandler(authService)
	auth.RegisterRoutes(api, authHandler, middleware.AuthMiddleware(env.JWTSecret))

	categoryRepo := category.NewRepository(db)
	categoryService := category.NewService(categoryRepo)
	categoryHandler := category.NewHandler(categoryService)
	category.RegisterAdminRoutes(
		api,
		categoryHandler,
		middleware.AuthMiddleware(env.JWTSecret),
		middleware.RequireRole("super_admin", "admin"),
	)

	supabaseStore := storage.NewSupabaseStorage(env.SupabaseURL, env.SupabaseKey, env.SupabaseBucket)
	articleRepo := article.NewRepository(db)
	articleService := article.NewService(articleRepo, supabaseStore)
	articleHandler := article.NewHandler(articleService)
	article.RegisterAdminRoutes(
		api,
		articleHandler,
		middleware.AuthMiddleware(env.JWTSecret),
		middleware.RequireRole("super_admin", "admin", "editor"),
	)
	article.RegisterPublicRoutes(api, articleHandler)
	category.RegisterPublicRoutes(api, categoryHandler, articleHandler.GetPublicByCategorySlug)

	dashboardRepo := dashboard.NewRepository(db)
	dashboardService := dashboard.NewService(dashboardRepo)
	dashboardHandler := dashboard.NewHandler(dashboardService)
	dashboard.RegisterAdminRoutes(
		api,
		dashboardHandler,
		middleware.AuthMiddleware(env.JWTSecret),
		middleware.RequireRole("super_admin", "admin", "editor"),
	)

	poliRepo := poli.NewRepository(db)
	poliService := poli.NewService(poliRepo)
	poliHandler := poli.NewHandler(poliService)
	poli.RegisterAdminRoutes(
		api,
		poliHandler,
		middleware.AuthMiddleware(env.JWTSecret),
		middleware.RequireRole("super_admin", "admin"),
	)

	doctorRepo := doctor.NewRepository(db)
	doctorService := doctor.NewService(doctorRepo)
	doctorHandler := doctor.NewHandler(doctorService)
	doctor.RegisterAdminRoutes(
		api,
		doctorHandler,
		middleware.AuthMiddleware(env.JWTSecret),
		middleware.RequireRole("super_admin", "admin"),
	)
	poli.RegisterPublicRoutes(api, poliHandler, doctorHandler.GetPublicByPoliSlug)
	doctor.RegisterPublicRoutes(api, doctorHandler)

	hospitalRepo := hospital.NewRepository(db)
	hospitalService := hospital.NewService(hospitalRepo)
	hospitalHandler := hospital.NewHandler(hospitalService)
	hospital.RegisterPublicRoutes(api, hospitalHandler)
	hospital.RegisterAdminRoutes(
		api,
		hospitalHandler,
		middleware.AuthMiddleware(env.JWTSecret),
		middleware.RequireRole("super_admin", "admin"),
	)

	addr := ":" + env.AppPort
	log.Printf("Starting Hospital News API server on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func seedInitialData(db *gorm.DB) {
	roles := []user.Role{
		{Name: "super_admin", Description: "Memiliki akses penuh ke seluruh sistem"},
		{Name: "admin", Description: "Mengelola berita, kategori, dan publikasi"},
		{Name: "editor", Description: "Membuat dan mengedit konten berita sesuai permission"},
	}
	for _, r := range roles {
		db.Where(user.Role{Name: r.Name}).FirstOrCreate(&r)
	}

	var count int64
	db.Model(&user.User{}).Count(&count)
	if count == 0 {
		var superAdminRole user.Role
		if err := db.Where("name = ?", "super_admin").First(&superAdminRole).Error; err == nil {
			hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
			if err == nil {
				db.Create(&user.User{
					Name:         "Super Admin",
					Email:        "admin@rumahsakit.com",
					PasswordHash: string(hash),
					RoleID:       superAdminRole.ID,
					IsActive:     true,
				})
				log.Println("Seeded default super_admin: admin@rumahsakit.com / admin123")
			}
		}
	}
}
