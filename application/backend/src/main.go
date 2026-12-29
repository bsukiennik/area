package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"main.go/admin"
	"main.go/auth"
	"main.go/guard"
	"main.go/health"
	"main.go/nodecatalog"
	"main.go/seed"
	"main.go/services"
	"main.go/services/discordapi"
	"main.go/services/discordchannels"
	"main.go/services/discordgateway"
	"main.go/services/githubapi"
	"main.go/services/providers"
	reactions "main.go/services/reactions"
	"main.go/services/webhooks"
	discordadapter "main.go/services/webhooks/discord"
	githubadapter "main.go/services/webhooks/github"
	"main.go/users"

	_ "main.go/docs"
	"main.go/workflows"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	_ "github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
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

func loadEnvironment() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}
}

func setupDatabase() *gorm.DB {
	db, err := connectDB()
	if err != nil {
		log.Fatal("Unable to connect to database: ", err)
	}

	if err := seed.Seed(db); err != nil {
		log.Fatal("Unable to seed database: ", err)
	}
	return db
}

func newRouter() *gin.Engine {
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
	return router
}

type webhookSetup struct {
	service           *webhooks.Service
	registry          *webhooks.Registry
	worker            *webhooks.Worker
	gateway           *discordgateway.Listener
	discordConfigured bool
	cancel            context.CancelFunc
}

// setupWebhooks composes the service-agnostic webhook core with the GitHub and
// Discord adapters and starts the background worker. Adding another service
// only needs another registration here; the core has no service-specific logic.
func setupWebhooks(db *gorm.DB) webhookSetup {
	githubConfig, err := githubadapter.LoadConfig()
	if err != nil {
		// The rest of the API must keep working when webhooks are not configured.
		log.Println("GitHub webhooks are not configured:", err)
	}
	githubClient := githubapi.New(0, githubConfig.APIURL, githubadapter.APIVersion)

	discordConfig, err := discordadapter.LoadConfig()
	if err != nil {
		log.Println("Discord webhooks are not configured:", err)
	}
	discordClient := discordapi.New(0, discordConfig.APIURL)

	registry := webhooks.NewRegistry()
	registry.Register(
		githubadapter.NewReceiver(githubConfig.WebhookSecret),
		githubadapter.NewCreator(githubClient, githubConfig.WebhookURL, githubConfig.WebhookSecret),
	)
	if discordConfig.BotToken != "" {
		// Discord has no inbound channel-event receiver; only a Creator is
		// registered. Its incoming webhooks are used by the reaction below.
		registry.Register(nil, discordadapter.NewCreator(discordClient, db, discordConfig.BotToken))
	}

	connections := providers.ServiceConnections{}
	reactionRegistry := webhooks.ReactionRegistry{
		reactions.AddCommentName:         reactions.NewAddComment(githubClient),
		reactions.ApprovePullRequestName: reactions.NewApprovePullRequest(githubClient),
		reactions.SendMessageName:        reactions.NewSendMessage(db, discordClient),
	}
	worker := webhooks.NewWorker(db, connections, workflows.MatchForEvent, reactionRegistry)
	ctx, cancel := context.WithCancel(context.Background())
	go worker.Start(ctx)

	// Discord messages arrive over the Gateway, not through an HTTP webhook.
	// They enter the same dispatcher as GitHub deliveries and are matched by
	// the same worker. The per-user allowlist decides which channels count.
	gateway := discordgateway.New(db, discordConfig.BotToken, worker.Dispatcher())
	if err := gateway.Start(ctx); err != nil {
		log.Println("Discord gateway listener not started:", err)
	}

	service := webhooks.NewService(db, registry, connections)
	return webhookSetup{
		service:           service,
		registry:          registry,
		worker:            worker,
		gateway:           gateway,
		discordConfigured: discordConfig.BotToken != "",
		cancel:            cancel,
	}
}

func serveSwagger(c *gin.Context) {
	if c.Param("any") == "/" {
		c.Redirect(http.StatusFound, "/swagger/index.html")
		return
	}
	ginSwagger.WrapHandler(swaggerFiles.Handler)(c)
}

func registerRoutes(router *gin.Engine, db *gorm.DB, webhook webhookSetup) {
	jwt := guard.JwtGuardWithDB(db)
	adminGuard := guard.AdminGuard(db)

	router.POST("/register", auth.Register(db))
	router.POST("/login", auth.Login(db))
	router.GET("/health", health.Handler(health.DefaultChecks(health.Options{
		DB:                db,
		WorkerHealthy:     webhook.worker.Healthy,
		GatewayHealthy:    webhook.gateway.Healthy,
		DiscordConfigured: webhook.discordConfigured,
		GitHubAPIURL:      os.Getenv("GITHUB_API_URL"),
		DiscordAPIURL:     os.Getenv("DISCORD_API_URL"),
	})...))
	router.GET("/swagger/*any", serveSwagger)

	router.GET("/services", jwt, services.GetServices(db))
	router.GET("/services/connections", jwt, providers.GetConnections(db))
	router.GET("/node-catalog", jwt, nodecatalog.GetNodeCatalog(db))
	router.GET("/workflows", jwt, workflows.GetWorkflows(db))
	router.POST("/workflows", jwt, workflows.CreateWorkflow(db))
	router.GET("/providers/oauth/github", jwt, providers.ConnectOAuthGithub(db))
	router.GET("/providers/oauth/github/callback", providers.GithubOAuthCallback(db))
	router.GET("/providers/oauth/discord", jwt, providers.ConnectOAuthDiscord(db))
	router.GET("/providers/oauth/discord/callback", providers.DiscordOAuthCallback(db))
	router.GET("/providers/discord/bot-invite", jwt, providers.DiscordBotInvite(db))
	router.GET("/users/me", jwt, users.GetMe(db))

	router.POST("/services/github/webhooks", jwt, webhooks.CreateGithubWebhook(webhook.service))
	router.POST("/services/discord/webhooks", jwt, webhooks.CreateDiscordWebhook(webhook.service))
	router.POST("/services/:service/webhooks", jwt, webhooks.CreateWebhook(webhook.service))
	router.GET("/services/discord/channels", jwt, discordchannels.List(db))
	router.POST("/services/discord/channels", jwt,
		discordchannels.CreateChannel(db, discordchannels.NewDiscordResolver(os.Getenv("DISCORD_BOT_TOKEN"))))
	router.DELETE("/services/discord/channels/:channel_id", jwt, discordchannels.DeleteChannel(db))

	// ENG-ADMIN: role-gated administration area.
	router.GET("/admin", adminGuard, admin.Overview(db))
	router.GET("/admin/users", adminGuard, admin.ListUsers(db))
	router.GET("/admin/users/:id", adminGuard, admin.GetUser(db))
	router.PATCH("/admin/users/:id", adminGuard, admin.UpdateUser(db))
	router.GET("/admin/users/:id/areas", adminGuard, admin.ListUserAreas(db))
	router.GET("/admin/services", adminGuard, admin.ListServices(db))
	router.GET("/admin/services/:id", adminGuard, admin.GetService(db))
	router.PATCH("/admin/services/:id", adminGuard, admin.UpdateService(db))
	router.GET("/admin/audit", adminGuard, admin.ListAudit(db))

	// External services cannot provide an AREA JWT: their deliveries are
	// authenticated by the signature checked inside the receiver adapter.
	router.POST("/webhooks/github", webhooks.GithubWebhookReceiver(webhook.registry, webhook.worker.Dispatcher(), "GitHub"))
	router.POST("/webhooks/:service", webhooks.WebhookReceiver(webhook.registry, webhook.worker.Dispatcher(), ""))
}

func run(router *gin.Engine) {
	addr := ":" + os.Getenv("PORT")
	if err := router.Run(addr); err != nil {
		log.Fatal("Unable to connect to port: ", err)
	}
	log.Println("Hello World!")
}

func main() {
	loadEnvironment()
	db := setupDatabase()
	router := newRouter()

	webhook := setupWebhooks(db)
	defer webhook.cancel()

	registerRoutes(router, db, webhook)
	run(router)
}
