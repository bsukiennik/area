package providers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"

	"main.go/services"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/rs/xid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
	"gorm.io/gorm"
)

func getGoogleOAuthConfig() (*oauth2.Config, string, error) {
	googleID := os.Getenv("GOOGLE_ID")
	googleSecret := os.Getenv("GOOGLE_SECRET")
	redirectURL := os.Getenv("GOOGLE_REDIRECT_URL")

	if googleID == "" || googleSecret == "" || redirectURL == "" {
		return nil, "", errors.New("Error retrieving google url infos")
	}

	googleConfig := &oauth2.Config{
		ClientID:     googleID,
		ClientSecret: googleSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"openid", "email", "https://www.googleapis.com/auth/gmail.send"},
		Endpoint:     endpoints.Google,
	}

	state := xid.New().String()
	return googleConfig, state, nil
}

func saveOAuthSession(c *gin.Context, state string) error {
	userID, _ := c.Get("user_id")
	session := sessions.Default(c)
	session.Set("state", state)
	session.Set("user_id", userID)
	return session.Save()
}

func ConnectOAuthGoogle(c *gin.Context) {
	config, state, err := getGoogleOAuthConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := saveOAuthSession(c, state); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)}) //Connexte et vérifie si il doit connecter)
}

func checkOAuthSession(c *gin.Context) (any, error) {
	session := sessions.Default(c)
	state := session.Get("state")
	userID := session.Get("user_id")

	if state == nil || state != c.Query("state") {
		return nil, errors.New("invalid OAuth state")
	}
	session.Delete("state")
	session.Delete("user_id")
	return userID, session.Save()
}

func getGoogleToken(c *gin.Context) (*oauth2.Token, error) {
	config, _, err := getGoogleOAuthConfig()
	if err != nil {
		return nil, err
	}
	return config.Exchange(c, c.Query("code"))
}

type googleUser struct {
	Sub   string `json:"sub"`
	Email string `json:"email"`
}

func requestGoogleUserInfo(c *gin.Context, token *oauth2.Token) (*http.Response, error) {
	client := oauth2.NewClient(c, oauth2.StaticTokenSource(token))
	response, err := client.Get("https://openidconnect.googleapis.com/v1/userinfo")
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, errors.New("google user lookup failed")
	}
	return response, nil
}

func readGoogleUserInfo(response *http.Response) (googleUser, error) {
	defer response.Body.Close()
	var user googleUser
	err := json.NewDecoder(response.Body).Decode(&user)
	return user, err
}

func getGoogleUserInfo(c *gin.Context, token *oauth2.Token) (googleUser, error) {
	response, err := requestGoogleUserInfo(c, token)
	if err != nil {
		return googleUser{}, err
	}
	return readGoogleUserInfo(response)
}

func saveGoogleConnection(db *gorm.DB, userID any, user googleUser, token *oauth2.Token) error {
	var google services.Service
	if err := db.Where("name = ?", "Google").First(&google).Error; err != nil {
		return err
	}
	id, err := strconv.ParseUint(userID.(string), 10, 64)
	if err != nil {
		return err
	}
	connection := ServiceConnection{
		UserID:            uint(id),
		ServiceID:         google.ID,
		ExternalAccountID: user.Sub,
		AccountName:       user.Email,
		AccessToken:       token.AccessToken,
		RefreshToken:      token.RefreshToken,
		TokenExpiresAt:    &token.Expiry,
	}
	return db.Create(&connection).Error
}

func findGoogleConnection(ctx context.Context, db *gorm.DB, userID uint) (*ServiceConnection, error) {
	var google services.Service
	if err := db.WithContext(ctx).Where("name = ?", "Google").First(&google).Error; err != nil {
		return nil, err
	}
	var connection ServiceConnection
	err := db.WithContext(ctx).Where("user_id = ? AND service_id = ?", userID, google.ID).Order("id DESC").First(&connection).Error
	if err != nil {
		return nil, err
	}
	return &connection, nil
}

func refreshGoogleTokenIfExpired(ctx context.Context, connection *ServiceConnection) (*oauth2.Token, error) {
	config, _, err := getGoogleOAuthConfig()
	if err != nil {
		return nil, err
	}
	oldToken := &oauth2.Token{
		AccessToken:  connection.AccessToken,
		RefreshToken: connection.RefreshToken,
		Expiry:       *connection.TokenExpiresAt,
	}
	return config.TokenSource(ctx, oldToken).Token()
}

func updateGoogleToken(ctx context.Context, db *gorm.DB, connection *ServiceConnection, token *oauth2.Token) error {
	if token.AccessToken == connection.AccessToken {
		return nil
	}
	return db.WithContext(ctx).Model(connection).Updates(ServiceConnection{
		AccessToken:    token.AccessToken,
		RefreshToken:   token.RefreshToken,
		TokenExpiresAt: &token.Expiry,
	}).Error
}

func ValidGoogleToken(ctx context.Context, db *gorm.DB, userID uint) (string, error) {
	connection, err := findGoogleConnection(ctx, db, userID)
	if err != nil {
		return "", err
	}
	token, err := refreshGoogleTokenIfExpired(ctx, connection)
	if err != nil {
		return "", err
	}
	if err := updateGoogleToken(ctx, db, connection, token); err != nil {
		return "", err
	}
	return token.AccessToken, nil
}

func redirectToServices(c *gin.Context) {
	frontendOrigin := os.Getenv("FRONTEND_ORIGIN")
	if frontendOrigin == "" {
		frontendOrigin = "http://localhost:5173"
	}
	c.Redirect(http.StatusSeeOther, strings.TrimRight(frontendOrigin, "/")+"/services")
}

func GoogleOAuthCallback(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := checkOAuthSession(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		token, err := getGoogleToken(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		user, err := getGoogleUserInfo(c, token)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		if err := saveGoogleConnection(db, userID, user, token); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		redirectToServices(c)
	}
}
