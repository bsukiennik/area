package main

import (
	"main.go/auth"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	_ "github.com/joho/godotenv"
	_ "github.com/swaggo/files"
	_ "github.com/swaggo/gin-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func connectDB() (*gorm.DB, error) {
	dbUrl := os.Getenv("DATABASE_URL")

	db, err := gorm.Open(postgres.Open(dbUrl), &gorm.Config{})
	return db, err
}

func main() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	db, err := connectDB()

	if err != nil {
		log.Fatal("Unable to connect to database: ", err)
	}

	router := gin.Default()

	router.POST("/register", auth.Register(db))
	router.POST("/login", auth.Login(db))

	port := os.Getenv("PORT")
	addr := ":" + port
	rerr := router.Run(addr)
	if rerr != nil {
		log.Fatal("Unable to connect to port: ", rerr)
	}

	log.Println("Hello World!")
	return
}
