package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"main.go/auth"
	"main.go/guard"
	"main.go/nodecatalog"
	"main.go/seed"
	"main.go/services"
	"main.go/services/githubapi"
	"main.go/services/providers"
	githubreactions "main.go/services/reactions"
	"main.go/services/webhooks"
	githubadapter "main.go/services/webhooks/github"
	"main.go/users"

	_ "main.go/docs"
	"main.go/workflows"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	_ "github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	_ "github.com/joho/godotenv"
	_ "github.com/swaggo/files"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func connectDB() (*gorm.DB, error) {
	dbUrl := os.Getenv("DATABASE_URL")

	db, err := gorm.Open(postgres.Open(dbUrl), &gorm.Config{})
	return db, err
}

// @title			AREA Backend API
// @version		1.0
// @description	Backend API for the AREA project.
// @BasePath		/
// @securityDefinitions.apikey	BearerAuth
// @in						header
// @name					Authorization
func corsMiddleware() gin.HandlerFunc {
	allowedOrigin := os.Getenv("FRONTEND_ORIGIN")

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			if allowedOrigin != "" && origin != allowedOrigin {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	db, err := connectDB()

	if err != nil {
		log.Fatal("Unable to connect to database: ", err)
	}

	if err := seed.Seed(db); err != nil {
		log.Fatal("Unable to seed database: ", err)
	}

	router := gin.Default()
	store := cookie.NewStore([]byte(os.Getenv("SESSION_SECRET")))

	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   3600,
		HttpOnly: true,
		Secure:   false, // HTTP localhost
		SameSite: http.SameSiteLaxMode,
	})

	router.Use(sessions.Sessions("area_session", store))
	router.Use(corsMiddleware())

	// Modules are composed here. The webhooks core is service-agnostic; each
	// external service supplies a receiver and a creator adapter.
	githubConfig, err := githubadapter.LoadConfig()
	if err != nil {
		// The rest of the API must keep working when webhooks are not configured.
		log.Println("GitHub webhooks are not configured:", err)
	}
	githubClient := githubapi.New(0, githubConfig.APIURL, githubadapter.APIVersion)

	registry := webhooks.NewRegistry()
	registry.Register(
		githubadapter.NewReceiver(githubConfig.WebhookSecret),
		githubadapter.NewCreator(githubClient, githubConfig.WebhookURL, githubConfig.WebhookSecret),
	)

	connections := providers.GitHubConnections{}
	reactionRegistry := webhooks.ReactionRegistry{
		githubreactions.AddCommentName:         githubreactions.NewAddComment(githubClient),
		githubreactions.ApprovePullRequestName: githubreactions.NewApprovePullRequest(githubClient),
	}
	webhookWorker := webhooks.NewWorker(db, connections, workflows.MatchForEvent, reactionRegistry)
	dispatcherCtx, stopDispatcher := context.WithCancel(context.Background())
	defer stopDispatcher()
	go webhookWorker.Start(dispatcherCtx)

	webhookService := webhooks.NewService(db, registry, connections)

	router.POST("/register", auth.Register(db))
	router.POST("/login", auth.Login(db))
	router.GET("/swagger/*any", func(c *gin.Context) {
		if c.Param("any") == "/" {
			c.Redirect(http.StatusFound, "/swagger/index.html")
			return
		}
		ginSwagger.WrapHandler(swaggerFiles.Handler)(c)
	})
	router.GET("/services", guard.JwtGuard(), services.GetServices(db))
	router.GET("/services/connections", guard.JwtGuard(), providers.GetConnections(db))
	router.GET("/node-catalog", guard.JwtGuard(), nodecatalog.GetNodeCatalog(db))
	router.GET("/workflows", guard.JwtGuard(), workflows.GetWorkflows(db))
	router.POST("/workflows", guard.JwtGuard(), workflows.CreateWorkflow(db))
	router.GET("/providers/oauth/github", guard.JwtGuard(), providers.ConnectOAuthGithub(db))
	router.GET("/providers/oauth/github/callback", providers.GithubOAuthCallback(db))
	router.GET("/users/me", guard.JwtGuard(), users.GetMe(db))
	router.POST("/services/github/webhooks", guard.JwtGuard(), webhooks.CreateGithubWebhook(webhookService))
	router.POST("/services/:service/webhooks", guard.JwtGuard(), webhooks.CreateWebhook(webhookService))
	// External services cannot provide an AREA JWT: their deliveries are
	// authenticated by the signature checked inside the receiver adapter.
	router.POST("/webhooks/github", webhooks.GithubWebhookReceiver(registry, webhookWorker.Dispatcher(), "GitHub"))
	router.POST("/webhooks/:service", webhooks.WebhookReceiver(registry, webhookWorker.Dispatcher(), ""))

	port := os.Getenv("PORT")
	addr := ":" + port
	rerr := router.Run(addr)
	if rerr != nil {
		log.Fatal("Unable to connect to port: ", rerr)
	}

	log.Println("Hello World!")
	return
}
