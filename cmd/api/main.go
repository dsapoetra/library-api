package main

import (
	"log"
	"os"

	"github.com/dsapoetra/aws-learn-postgre/config"
	"github.com/dsapoetra/aws-learn-postgre/docs"
	"github.com/dsapoetra/aws-learn-postgre/handlers"
	"github.com/dsapoetra/aws-learn-postgre/repository"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"

	_ "github.com/dsapoetra/aws-learn-postgre/docs" // swagger docs
)

// @title Library Management API
// @version 1.0
// @description This is a Library Management System API that handles authors, books, members, and borrowing operations.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@libraryapi.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host http://a84d4da06939845e49fb727dbd2beb3a-1106889284.us-east-1.elb.amazonaws.com/ @BasePath /api/v1
// @schemes http https
func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load configuration
	cfg := config.LoadConfig()

	// Connect to database
	db, err := cfg.ConnectDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Get base path from environment
	basePath := os.Getenv("SWAGGER_BASE_PATH")
	if basePath == "" {
		basePath = "/api/v1"
	}

	// Get host from environment
	swaggerHost := os.Getenv("SWAGGER_HOST")
	if swaggerHost == "" {
		swaggerHost = "localhost:8080"
	}

	// Update Swagger configuration
	docs.SwaggerInfo.BasePath = basePath
	docs.SwaggerInfo.Host = swaggerHost
	docs.SwaggerInfo.Schemes = []string{"http"}

	e := echo.New()

	// Swagger endpoint
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Initialize repositories
	authorRepo := repository.NewAuthorRepository(db)
	bookRepo := repository.NewBookRepository(db)
	memberRepo := repository.NewMemberRepository(db)
	borrowingRepo := repository.NewBorrowingRepository(db)

	// Initialize handlers
	authorHandler := handlers.NewAuthorHandler(authorRepo)
	bookHandler := handlers.NewBookHandler(bookRepo)
	memberHandler := handlers.NewMemberHandler(memberRepo)
	borrowingHandler := handlers.NewBorrowingHandler(borrowingRepo)

	// Initialize Echo

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.DELETE, echo.PATCH, echo.OPTIONS},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))
	// Health check endpoint
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{
			"status":  "healthy",
			"message": "Library Management API is running",
		})
	})

	// ✅ Configure Swagger servers
	docs.SwaggerInfo.Host = os.Getenv("SWAGGER_HOST")
	if docs.SwaggerInfo.Host == "" {
		docs.SwaggerInfo.Host = "http://a84d4da06939845e49fb727dbd2beb3a-1106889284.us-east-1.elb.amazonaws.com"
	}
	docs.SwaggerInfo.Schemes = []string{"http", "https"}

	// API v1 routes
	v1 := e.Group("/api/v1")

	// Author routes
	authors := v1.Group("/authors")
	authors.GET("", authorHandler.GetAllAuthors)
	authors.GET("/:id", authorHandler.GetAuthorByID)
	authors.POST("", authorHandler.CreateAuthor)
	authors.PUT("/:id", authorHandler.UpdateAuthor)
	authors.DELETE("/:id", authorHandler.DeleteAuthor)

	// Book routes
	books := v1.Group("/books")
	books.GET("", bookHandler.GetAllBooks)
	books.GET("/:id", bookHandler.GetBookByID)
	books.POST("", bookHandler.CreateBook)
	books.PUT("/:id", bookHandler.UpdateBook)
	books.DELETE("/:id", bookHandler.DeleteBook)

	// Member routes
	members := v1.Group("/members")
	members.GET("", memberHandler.GetAllMembers)
	members.GET("/:id", memberHandler.GetMemberByID)
	members.POST("", memberHandler.CreateMember)
	members.PUT("/:id", memberHandler.UpdateMember)
	members.DELETE("/:id", memberHandler.DeleteMember)

	// Borrowing routes
	borrowings := v1.Group("/borrowings")
	borrowings.GET("", borrowingHandler.GetAllBorrowings)
	borrowings.GET("/:id", borrowingHandler.GetBorrowingByID)
	borrowings.GET("/member/:memberID", borrowingHandler.GetBorrowingsByMember)
	borrowings.POST("", borrowingHandler.BorrowBook)
	borrowings.PUT("/:id/return", borrowingHandler.ReturnBook)
	borrowings.DELETE("/:id", borrowingHandler.DeleteBorrowing)

	// Start server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)
	if err := e.Start(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
