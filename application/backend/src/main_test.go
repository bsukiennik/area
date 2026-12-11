package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestVersionHandler(t *testing.T) {
	originalVersion, originalCommit, originalShortCommit := version, commit, shortCommit
	t.Cleanup(func() {
		version, commit, shortCommit = originalVersion, originalCommit, originalShortCommit
	})
	version, commit, shortCommit = "1.2.3", "abc1234def", "abc1234"

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/version", versionHandler())

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/version", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var body struct {
		Version     string `json:"version"`
		Commit      string `json:"commit"`
		ShortCommit string `json:"short_commit"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	if body.Version != "1.2.3" || body.Commit != "abc1234def" || body.ShortCommit != "abc1234" {
		t.Fatalf("unexpected version payload: %+v", body)
	}
}
