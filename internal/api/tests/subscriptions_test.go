package api_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"stackbridge/internal/api"
	m "stackbridge/internal/model"
)

func setupSummaryTest(payload string) (
	*api.SubscriptionsHandler, *httptest.ResponseRecorder, *http.Request, *SubscriptionsRepositoryMock,
) {
	mockRepo := &SubscriptionsRepositoryMock{}
	handler := api.NewSubscriptionsHandler(mockRepo)
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/subscriptions/summary",
		bytes.NewBufferString(payload),
	)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	return handler, w, req, mockRepo
}

func TestGetSubscriptionsSum_InvertedDatesReturnsBadRequest(t *testing.T) {
	// Arrange
	payload := `{
		"start_date": "2026-12-31T00:00:00Z",
		"end_date": "2026-01-01T00:00:00Z",
		"user_id": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
		"service_name": "Netflix"
	}`

	handler, w, req, _ := setupSummaryTest(payload)

	// Act
	handler.GetSubscriptionsSum(w, req)

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status: http.StatusBadRequest, got %d", w.Code)
	}
}

func TestGetSubscriptionsSum_JSONDecodingFailure(t *testing.T) {
	// Arrange
	payload := `{ invalid-json }`
	handler, w, req, _ := setupSummaryTest(payload)

	// Act
	handler.GetSubscriptionsSum(w, req)

	// Assert
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("Expected status: http.StatusUnprocessableEntity, got %d", w.Code)
	}
}

func TestGetSubscriptionsSum_InvalidMissingStartDate(t *testing.T) {
	// Arrange
	payload := `{
		"end_date": "2026-01-02T00:00:00Z",
		"user_id": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
		"service_name": "Netflix"
	}`
	handler, w, req, _ := setupSummaryTest(payload)

	// Act
	handler.GetSubscriptionsSum(w, req)

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status: http.StatusBadRequest, got %d", w.Code)
	}
}

func TestGetSubscriptionsSum_InvalidMissingEndDate(t *testing.T) {
	// Arrange
	payload := `{
		"start_date": "2026-01-02T00:00:00Z",
		"user_id": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
		"service_name": "Netflix"
	}`
	handler, w, req, _ := setupSummaryTest(payload)

	// Act
	handler.GetSubscriptionsSum(w, req)

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status: http.StatusBadRequest, got %d", w.Code)
	}
}

func TestGetSubscriptionsSum_InvalidMissingUserId(t *testing.T) {
	// Arrange
	payload := `{
		"start_date": "2026-01-01T00:00:00Z",
		"end_date": "2026-01-02T00:00:00Z",
		"service_name": "Netflix"
	}`
	handler, w, req, _ := setupSummaryTest(payload)

	// Act
	handler.GetSubscriptionsSum(w, req)

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status: http.StatusBadRequest, got %d", w.Code)
	}
}

func TestGetSubscriptionsSum_StartDateIsLaterThanEndDate(t *testing.T) {
	// Arrange
	payload := `{
		"start_date": "2026-12-31T00:00:00Z",
		"end_date": "2026-01-01T00:00:00Z",
		"user_id": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
		"service_name": "Netflix"
	}`
	handler, w, req, _ := setupSummaryTest(payload)

	// Act
	handler.GetSubscriptionsSum(w, req)

	// Assert
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status: http.StatusBadRequest, got %d", w.Code)
	}
}

func TestGetSubscriptionsSum_DbExecutionFailure(t *testing.T) {
	// Arrange
	payload := `{
		"start_date": "2026-01-01T00:00:00Z",
		"end_date": "2026-01-02T00:00:00Z",
		"user_id": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
		"service_name": "Netflix"
	}`
	handler, w, req, r := setupSummaryTest(payload)
	r.GetSubscriptionsSumFn = func(ctx context.Context, data *m.SubscriptionsSum) (*m.SubscriptionsSummary, error) {
		return nil, errors.New("Db Connection Failure")
	}

	// Act
	handler.GetSubscriptionsSum(w, req)

	// Assert
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status: http.StatusInternalServerError, got %d", w.Code)
	}
}

func TestGetSubscriptionsSum_SuccessWithoutServiceName(t *testing.T) {
	// Arrange
	payload := `{
		"start_date": "2026-01-01T00:00:00Z",
		"end_date": "2026-01-02T00:00:00Z",
		"user_id": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"
	}`
	handler, w, req, r := setupSummaryTest(payload)
	r.GetSubscriptionsSumFn = func(ctx context.Context, data *m.SubscriptionsSum) (*m.SubscriptionsSummary, error) {
		return &m.SubscriptionsSummary{}, nil
	}

	// Act
	handler.GetSubscriptionsSum(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Errorf("Expected status: http.StatusOK, got %d", w.Code)
	}
}
