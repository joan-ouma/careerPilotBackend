package main

import (
	"log"
	"os"

	"careerpilot/internal/config"
	"careerpilot/internal/handlers"
	"careerpilot/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Connect to MongoDB
	config.ConnectDB()

	// Create Gin router
	router := gin.Default()

	// CORS middleware - FIXED VERSION
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-User-ID")
		c.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Public routes (no authentication required)
	public := router.Group("/api")
	{
		// Auth routes
		auth := public.Group("/auth")
		{
			auth.POST("/register", handlers.Register)
			auth.POST("/login", handlers.Login)
			auth.POST("/forgot-password", handlers.RequestPasswordReset)
			auth.POST("/reset-password", handlers.ResetPassword)
		}

		public.GET("/debug/user", handlers.DebugCheckUser)

		// Career-specific public info
		public.GET("/", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"app":         "CareerPilot Kenya",
				"version":     "1.0.0",
				"description": "Career guidance platform for Kenyan students",
				"features": []string{
					"RIASEC Personality Assessment",
					"University Course Recommendations",
					"KUCCPS Course Requirements",
					"Career Path Matching",
				},
			})
		})

		// Get basic career stats
		public.GET("/career-stats", handlers.GetCareerStats)
	}

	// Apply authentication middleware to protected routes
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		// Career assessment routes
		assessment := protected.Group("/assessment")
		{
			assessment.GET("/questions", handlers.GetQuestions)
			assessment.POST("/submit", handlers.SubmitTestAndRecommend)
			assessment.GET("/gemini", handlers.GetUserRecommendations)
			assessment.POST("/chat/message", handlers.ChatWithBot)
		}

		// Career exploration routes
		careers := protected.Group("/careers")
		{
			careers.GET("/recommended", handlers.GetRecommendedCareers)
			careers.GET("/all", handlers.GetAllCourses)
			careers.GET("/search", handlers.SearchCourses)
			careers.GET("/:id", handlers.GetCourseDetails)
		}

		// User profile routes
		profile := protected.Group("/profile")
		{
			profile.GET("/", handlers.GetProfile)
			profile.PUT("/", handlers.UpdateProfile)
			profile.GET("/career-path", handlers.GetUserCareerPath)
		}

		// Chat routes
		chat := protected.Group("/chat")
		{
			chat.GET("/history", handlers.GetChatHistory)
		}
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 CareerPilot Backend starting on port %s", port)
	log.Printf("📊 Career Assessment API Ready!")
	log.Fatal(router.Run(":" + port))
}
