package services

import (
	"encoding/json"
	"errors"
	"io"
	_ "log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/rs/xid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"gorm.io/gorm"
)

type githubUser struct {
	ID int `json:"id"`
	Login string `json:"login"`
}

type Service struct {
	ID uint `gorm:"column:id"`
	Name string `gorm:"column:name"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

type ServiceConnection struct {
    ID uint `gorm:"column:id;primaryKey"`
    UserID uint `gorm:"column:user_id"`
    ServiceID uint `gorm:"column:service_id"`
	ExternalAccountID string `gorm:"column:external_account_id"`
	AccountName string `gorm:"column:account_name"`
    AccessToken string `gorm:"column:access_token"`
    TokenExpiresAt *time.Time `gorm:"column:token_expires_at"`
    RefreshToken string `gorm:"column:refresh_token"`
    RefreshTokenExpiresAt *time.Time `gorm:"column:token_expires_at"`
    CreatedAt time.Time `gorm:"column:created_at"`
    UpdatedAt time.Time `gorm:"column:updated_at"`
}

func GetGithubOAuthURL() (*oauth2.Config, string, error) {
	githubID := os.Getenv("GITHUB_ID")
	githubSecret := os.Getenv("GITHUB_SECRET")
	redirectURL := os.Getenv("GITHUB_REDIRECT_URL")

	if githubID == "" || githubSecret == "" || redirectURL == "" {
		return nil, "", errors.New("Error retrieving github url infos")
	}

	githubConfig := &oauth2.Config{
		ClientID: githubID,
		ClientSecret: githubSecret,
		RedirectURL: redirectURL,
		Scopes: []string{
			"user",
			"repo",
		},
		Endpoint: github.Endpoint,
	}

	state := xid.New().String()
	return githubConfig, state, nil
}


func ConnectOAuthGithub(_ *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		config, state, err := GetGithubOAuthURL()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "0" + err.Error()})
			return
		}

		redirectURL := config.AuthCodeURL(state)

		userID, _ := c.Get("user_id")
		session := sessions.Default(c)
		session.Set("state", state)
		session.Set("user_id", userID)

		serr := session.Save()
		if serr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "1" + serr.Error()})
			return
		}

		c.Redirect(http.StatusSeeOther, redirectURL)
	}
}

func CreateConnection(c *gin.Context, token *oauth2.Token, db *gorm.DB, user githubUser, userID any) *ServiceConnection {
	var githubService Service

	if err := db.Where("name = ?", "GitHub").First(&githubService).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "2" + err.Error()})
		return nil
	}

	userIDUint, err := strconv.ParseUint(userID.(string), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return nil
	}

	var refreshTokenExpiresAt *time.Time
	if token.RefreshToken != "" {
		expiry := time.Now().Add(183 * 24 * time.Hour)
		refreshTokenExpiresAt = &expiry
	}

	connection := &ServiceConnection{
		UserID: uint(userIDUint),
		ServiceID: githubService.ID,
		ExternalAccountID: strconv.Itoa(user.ID),
		AccountName: user.Login,
		AccessToken: token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenExpiresAt: &token.Expiry,
		RefreshTokenExpiresAt: refreshTokenExpiresAt,
	}
	return connection
}

func GithubOAuthCallback(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		state := session.Get("state")
		userID := session.Get("user_id")

		if state == nil || state != c.Query("state") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Session state is not set properly"})
			return
		}
		session.Delete("state")
		session.Delete("user_id")
		if err := session.Save(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "3" + err.Error()})
			return
		}

		config, _, err := GetGithubOAuthURL()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "4" + err.Error()})
			return
		}

		code := c.Query("code")
		token, err := config.Exchange(c, code)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "5" + err.Error()})
			return
		}

		client := config.Client(c.Request.Context(), token)
		userInfos, err := client.Get("https://api.github.com/user")

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "6" + err.Error()})
			return
		}
		if userInfos.StatusCode != http.StatusOK {
			c.JSON(http.StatusBadGateway, gin.H{"error": "GitHub user lookup failed"})
			return
		}
		defer userInfos.Body.Close()

		info, err := io.ReadAll(userInfos.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "7" + err.Error()})
			return
		}

		var user githubUser
		// log.Println(info)
		err = json.Unmarshal(info, &user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "8" + err.Error()})
			return
		}

		connection := CreateConnection(c, token, db, user, userID)
		if connection == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Github service not found"})
			return
		}
		if err := db.Create(connection).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "9" + err.Error()})
			return
		}

		redirectURL, err := url.Parse("/islogin")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "10" + err.Error()})
			return
		}

		query, err := url.ParseQuery(redirectURL.RawQuery)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "11" + err.Error()})
			return
		}

		query.Add("id", strconv.Itoa(user.ID))
		query.Add("login", user.Login)
		query.Add("source", "github")
		redirectURL.RawQuery = query.Encode()

		c.Redirect(http.StatusSeeOther, redirectURL.String())
	}
}
