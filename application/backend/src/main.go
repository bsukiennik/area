package main

import (
	"log"
	"net/http"
	"os"

	"main.go/auth"
	"main.go/guard"
	"main.go/migrations"
	"main.go/services"
	"main.go/services/providers"
	"main.go/users"

	_ "main.go/docs"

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
func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	db, err := connectDB()

	if err != nil {
		log.Fatal("Unable to connect to database: ", err)
	}

	if err := migrations.Migrate(db); err != nil {
		log.Fatal("Unable to migrate database: ", err)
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
	router.GET("/providers/oauth/github", guard.JwtGuard(), providers.ConnectOAuthGithub(db))
	router.GET("/providers/oauth/github/callback", providers.GithubOAuthCallback(db))
	router.GET("/users/me", guard.JwtGuard(), users.GetMe(db))

	port := os.Getenv("PORT")
	addr := ":" + port
	rerr := router.Run(addr)
	if rerr != nil {
		log.Fatal("Unable to connect to port: ", rerr)
	}

	log.Println("Hello World!")
	return
}
