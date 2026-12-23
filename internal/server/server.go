package server

import (
	"context"
	"net/http"

	"library-management-api/internal/config"
	"library-management-api/internal/database"
	"library-management-api/internal/middleware"
	"library-management-api/internal/modules/auth"
	"library-management-api/internal/modules/authors"
	"library-management-api/internal/modules/books"
	"library-management-api/internal/modules/categories"
	"library-management-api/internal/modules/dashboard"
	"library-management-api/internal/modules/fines"
	"library-management-api/internal/modules/loans"
	"library-management-api/internal/modules/members"
	"library-management-api/internal/modules/publishers"
	"library-management-api/internal/modules/reports"
	"library-management-api/internal/modules/reservations"
	"library-management-api/internal/platform/jwt"
	"library-management-api/internal/platform/password"
	"library-management-api/internal/platform/validator"

	"github.com/labstack/echo/v4"
	emw "github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
)

type Server struct {
	echo *echo.Echo
	cfg  *config.Config
	db   *database.DB
}

func New(cfg *config.Config, db *database.DB) *Server {
	e := echo.New()
	e.Validator = validator.New()
	e.HTTPErrorHandler = middleware.ErrorHandler()

	// Global middleware
	e.Use(emw.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.Logger())
	e.Use(emw.CORSWithConfig(emw.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete},
	}))
	e.Use(emw.BodyLimit("1M"))

	rl := middleware.NewRateLimiter(rate.Limit(20), 60) // 20 rps, burst 60
	e.Use(rl.Middleware())

	hasher := password.NewHasher(cfg.BcryptCost)
	jwtManager := jwt.NewManager(cfg.JWTSecret, cfg.JWTAccessExpiry, cfg.JWTRefreshExpiry)

	pool := db.Pool

	// Auth
	authRepo := auth.NewRepository(pool)
	authSvc := auth.NewService(authRepo, hasher, jwtManager, cfg)
	authHandler := auth.NewHandler(authSvc)

	// Authors
	authorRepo := authors.NewRepository(pool)
	authorSvc := authors.NewService(authorRepo)
	authorHandler := authors.NewHandler(authorSvc)

	// Categories
	catRepo := categories.NewRepository(pool)
	catSvc := categories.NewService(catRepo)
	catHandler := categories.NewHandler(catSvc)

	// Publishers
	pubRepo := publishers.NewRepository(pool)
	pubSvc := publishers.NewService(pubRepo)
	pubHandler := publishers.NewHandler(pubSvc)

	// Books
	bookRepo := books.NewRepository(pool)
	bookSvc := books.NewService(bookRepo, pool)
	bookHandler := books.NewHandler(bookSvc)

	// Members
	memberRepo := members.NewRepository(pool)
	memberSvc := members.NewService(memberRepo)
	memberHandler := members.NewHandler(memberSvc)

	// Loans
	loanRepo := loans.NewRepository(pool)
	loanSvc := loans.NewService(loanRepo, pool, cfg)
	loanHandler := loans.NewHandler(loanSvc)

	// Reservations
	resRepo := reservations.NewRepository(pool)
	resSvc := reservations.NewService(resRepo, pool, cfg)
	resHandler := reservations.NewHandler(resSvc)

	// Fines
	fineRepo := fines.NewRepository(pool)
	fineSvc := fines.NewService(fineRepo, pool)
	fineHandler := fines.NewHandler(fineSvc)

	// Dashboard & Reports
	dashHandler := dashboard.NewHandler(pool)
	reportHandler := reports.NewHandler(pool)

	api := e.Group("/api/v1")

	// Health
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// ---- Auth ----
	authG := api.Group("/auth")
	authG.POST("/register", authHandler.Register)
	authG.POST("/login", authHandler.Login)
	authG.POST("/refresh", authHandler.Refresh)
	authG.POST("/logout", authHandler.Logout, middleware.Auth(jwtManager))
	authG.GET("/me", authHandler.Me, middleware.Auth(jwtManager))
	authG.POST("/change-password", authHandler.ChangePassword, middleware.Auth(jwtManager))

	// Authenticated group
	authMW := middleware.Auth(jwtManager)
	adminOnly := middleware.RequireRoles("ADMIN")
	staff := middleware.RequireRoles("ADMIN", "LIBRARIAN")

	// ---- Authors ----
	authorsG := api.Group("/authors", authMW)
	authorsG.POST("", authorHandler.Create, staff)
	authorsG.GET("", authorHandler.List)
	authorsG.GET("/:id", authorHandler.Get)
	authorsG.PATCH("/:id", authorHandler.Update, staff)
	authorsG.DELETE("/:id", authorHandler.Delete, staff)

	// ---- Categories ----
	catsG := api.Group("/categories", authMW)
	catsG.POST("", catHandler.Create, staff)
	catsG.GET("", catHandler.List)
	catsG.GET("/:id", catHandler.Get)
	catsG.PATCH("/:id", catHandler.Update, staff)
	catsG.DELETE("/:id", catHandler.Delete, staff)

	// ---- Publishers ----
	pubsG := api.Group("/publishers", authMW)
	pubsG.POST("", pubHandler.Create, staff)
	pubsG.GET("", pubHandler.List)
	pubsG.GET("/:id", pubHandler.Get)
	pubsG.PATCH("/:id", pubHandler.Update, staff)
	pubsG.DELETE("/:id", pubHandler.Delete, staff)

	// ---- Books ----
	booksG := api.Group("/books", authMW)
	booksG.POST("", bookHandler.Create, staff)
	booksG.GET("", bookHandler.Search) // all authenticated can search
	booksG.GET("/search", bookHandler.Search)
	booksG.GET("/:id", bookHandler.Get)
	booksG.PATCH("/:id", bookHandler.Update, staff)
	booksG.DELETE("/:id", bookHandler.Delete, adminOnly)
	booksG.GET("/:id/copies", bookHandler.ListCopies, staff)
	booksG.GET("/:id/availability", bookHandler.Availability)
	booksG.POST("/:id/copies", bookHandler.AddCopies, staff)

	// ---- Members ----
	membersG := api.Group("/members", authMW)
	membersG.POST("", memberHandler.Create, staff)
	membersG.GET("", memberHandler.List, staff)
	membersG.GET("/:id", memberHandler.Get) // ownership check inside handler
	membersG.PATCH("/:id", memberHandler.Update, staff)
	membersG.PATCH("/:id/status", memberHandler.UpdateStatus, adminOnly)

	// ---- Loans ----
	loansG := api.Group("/loans", authMW)
	loansG.POST("", loanHandler.Issue, staff)
	loansG.GET("", loanHandler.List, staff)
	loansG.GET("/active", loanHandler.ListActive, staff)
	loansG.GET("/overdue", loanHandler.ListOverdue, staff)
	loansG.GET("/my-loans", loanHandler.MyLoans)
	loansG.GET("/:id", loanHandler.Get)
	loansG.POST("/:id/return", loanHandler.Return, staff)

	// ---- Reservations ----
	resG := api.Group("/reservations", authMW)
	resG.POST("", resHandler.Create)
	resG.GET("", resHandler.List, staff)
	resG.GET("/my-reservations", resHandler.MyReservations)
	resG.GET("/:id", resHandler.Get)
	resG.PATCH("/:id/cancel", resHandler.Cancel)
	resG.PATCH("/:id/fulfill", resHandler.Fulfill, staff)

	// ---- Fines ----
	finesG := api.Group("/fines", authMW)
	finesG.GET("", fineHandler.List, staff)
	finesG.GET("/my-fines", fineHandler.MyFines)
	finesG.GET("/:id", fineHandler.Get)
	finesG.POST("/:id/payments", fineHandler.Pay, staff)
	finesG.PATCH("/:id/waive", fineHandler.Waive, staff)

	api.GET("/payments", fineHandler.Payments, authMW, staff)

	// ---- Dashboard & Reports ----
	api.GET("/dashboard/overview", dashHandler.Overview, authMW, staff)
	api.GET("/reports/popular-books", reportHandler.PopularBooks, authMW, staff)
	api.GET("/reports/overdue", reportHandler.Overdue, authMW, staff)
	api.GET("/reports/borrowing", reportHandler.Borrowing, authMW, staff)
	api.GET("/reports/inventory", reportHandler.Inventory, authMW, staff)

	return &Server{echo: e, cfg: cfg, db: db}
}

func (s *Server) Start(addr string) error {
	return s.echo.Start(addr)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.echo.Shutdown(ctx)
}