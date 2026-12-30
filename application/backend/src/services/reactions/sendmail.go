package reactions

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"gorm.io/gorm"
	"main.go/contracts"
	"main.go/services/providers"
)

const SendGmailMessageName = "Send Gmail message"

const gmailSendURL = "https://gmail.googleapis.com/gmail/v1/users/me/messages/send"

type SendGmailMessage struct {
	DB *gorm.DB
}

func NewSendGmailMessage(db *gorm.DB) *SendGmailMessage {
	return &SendGmailMessage{DB: db}
}

func (h *SendGmailMessage) Name() string { return SendGmailMessageName }

func (h *SendGmailMessage) Execute(ctx context.Context, rc contracts.ReactionContext) error {
	ownerID, err := findWorkflowOwner(ctx, h.DB, rc.WorkflowID)
	if err != nil {
		return err
	}
	token, err := findGoogleToken(ctx, h.DB, ownerID)
	if err != nil {
		return err
	}
	email, err := findGoogleEmail(ctx, h.DB, ownerID)
	if err != nil {
		return err
	}
	message := buildGmailMessage(email, "AREA", "Une action AREA a été déclenchée.")
	return sendGmailMessage(ctx, token, encodeGmailMessage(message))
}

func findWorkflowOwner(ctx context.Context, db *gorm.DB, workflowID int64) (uint, error) {
	var ownerID uint
	query := "SELECT owner_id FROM workflows WHERE id = ?"
	err := db.WithContext(ctx).Raw(query, workflowID).Scan(&ownerID).Error
	if err != nil {
		return 0, err
	}
	if ownerID == 0 {
		return 0, errors.New("workflow not found")
	}
	return ownerID, nil
}

func findGoogleToken(ctx context.Context, db *gorm.DB, userID uint) (string, error) {
	connections := providers.GitHubConnections{}
	connection, err := connections.Get(ctx, db, userID, "Google")
	if err != nil {
		return "", err
	}
	return connections.ValidToken(connection)
}

func findGoogleEmail(ctx context.Context, db *gorm.DB, userID uint) (string, error) {
	var email string
	query := `SELECT sc.account_name FROM service_connections sc
		JOIN services s ON s.id = sc.service_id
		WHERE sc.user_id = ? AND s.name = 'Google'
		ORDER BY sc.id DESC LIMIT 1`
	err := db.WithContext(ctx).Raw(query, userID).Scan(&email).Error
	if err != nil {
		return "", err
	}
	if email == "" {
		return "", errors.New("google email not found")
	}
	return email, nil
}

func buildGmailMessage(to, subject, body string) string {
	return fmt.Sprintf("To: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=\"UTF-8\"\r\n\r\n%s", to, subject, body)
}

func encodeGmailMessage(message string) string {
	return base64.URLEncoding.EncodeToString([]byte(message))
}

func sendGmailMessage(ctx context.Context, token, raw string) error {
	body, err := json.Marshal(map[string]string{"raw": raw})
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, gmailSendURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("gmail send failed: status %d", response.StatusCode)
	}
	return nil
}
