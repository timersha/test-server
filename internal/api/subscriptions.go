package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	l "stackbridge/internal/logger"
	m "stackbridge/internal/model"
	repo "stackbridge/internal/repository"
	"strconv"
	"time"

	uuid "github.com/google/uuid"
)

const (
	dbTimeout    = 5 * time.Second
	maxBodyBytes = 1024 * 1024
)

type SubscriptionsRepository interface {
	GetSubscription(ctx context.Context, id int64) (*m.Subscription, error)
	GetSubscriptions(ctx context.Context, limit, offset int) ([]m.Subscription, error)
	CreateSubscription(ctx context.Context, s *m.CreateSubscription) (*m.Subscription, error)
	UpdateSubscription(ctx context.Context, s *m.Subscription) (*m.Subscription, error)
	DeleteSubscription(ctx context.Context, id int64) error
	GetSubscriptionsSum(ctx context.Context, s *m.SubscriptionsSum) (*m.SubscriptionsSummary, error)
}

type SubscriptionsHandler struct {
	r SubscriptionsRepository
}

func NewSubscriptionsHandler(repo SubscriptionsRepository) *SubscriptionsHandler {
	return &SubscriptionsHandler{r: repo}
}

// GetSubscription godoc
// @Summary      Get a subscription
// @Description  Fetch a single subscription record by its unique numeric ID
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id   query     int  true  "Subscription ID"
// @Success      200  {object}  model.Subscription
// @Failure      400  {string}  string "Invalid ID parameter"
// @Failure      404  {string}  string "Subscription not found"
// @Router       /subscription [get]
func (h *SubscriptionsHandler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil {
		l.Error(ctx,
			fmt.Sprintf("Couldn't parse user_id with error: %s", err.Error()),
		)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	c, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	s, err := h.r.GetSubscription(c, id)
	if err != nil {
		if errors.Is(err, repo.ErrRecordNotFound) {
			l.Error(ctx,
				fmt.Sprintf("Entry in DB with user_id: %d not found with error: %s", id, err.Error()),
			)
			http.Error(w, "Subscription not found", http.StatusNotFound)
			return
		}
		l.Error(ctx,
			fmt.Sprintf("Failed to find entry in DB with user_id: %d with error: %s", id, err.Error()),
		)
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(s)
}

// GetSubscriptions godoc
// @Summary      List paginated subscriptions
// @Description  Retrieve a scrollable segment array of existing system subscriptions ordered by creation times
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        limit   query     int  true  "Maximum number of records to return"  default(10)
// @Param        offset  query     int  true  "Number of data records to skip ahead" default(0)
// @Success      200     {array}   model.Subscription
// @Failure      400     {string}  string "Missing or invalid offset/limit parameters"
// @Failure      404     {string}  string "Query evaluation execution failed"
// @Router       /subscriptions [get]
func (h *SubscriptionsHandler) GetSubscriptions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	query := r.URL.Query()

	limitStr := query.Get("limit")
	if limitStr == "" {
		limitStr = "10"
	}

	limit, err := strconv.ParseInt(limitStr, 10, 64)
	if err != nil {
		l.Error(ctx,
			fmt.Sprintf("Failed to parse limit with error %s:", err.Error()),
		)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if 100 <= limit || limit <= 0 {
		errStr := fmt.Sprintf(
			"Validation failed: limit must be '100 >= limit > 0', got %d", limit,
		)
		l.Error(ctx, errStr)
		http.Error(w, errStr, http.StatusBadRequest)
		return
	}

	offsetStr := query.Get("offset")
	if offsetStr == "" {
		offsetStr = "0"
	}
	offset, err := strconv.ParseInt(offsetStr, 10, 64)
	if err != nil {
		errStr := fmt.Sprintf("Failed to parse offset with error: %s", err.Error())
		l.Error(ctx, errStr)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if offset < 0 {
		errStr := fmt.Sprintf(
			"Validation failed: offset cannot be negative numbers, got %d", offset,
		)
		l.Error(ctx, errStr)
		http.Error(w, errStr, http.StatusBadRequest)
		return
	}

	c, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	s, err := h.r.GetSubscriptions(c, int(limit), int(offset))
	if err != nil {
		l.Error(ctx,
			fmt.Sprintf("Failed to get subscriptions from DB with error: %s", err.Error()),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if s == nil {
		s = make([]m.Subscription, 0)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(s)
}

// CreateSubscription godoc
// @Summary      Create a new subscription
// @Description  Insert a brand new subscription contract dataset payload
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription  body      model.CreateSubscription  true  "Create Subscription Payload"
// @Success      200           {object}  model.Subscription
// @Failure      400           {string}  string "Invalid JSON body payload format"
// @Router       /subscriptions [post]
func (h *SubscriptionsHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	defer func() {
		_, _ = io.Copy(io.Discard, r.Body)
		err := r.Body.Close()
		if err != nil {
			l.Error(ctx,
				fmt.Sprintf("Failed to close body with error: %s", err.Error()),
			)
		}
	}()

	var s m.CreateSubscription
	err := json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		l.Error(ctx,
			fmt.Sprintf("Failed to decode body with error: %s", err.Error()),
		)
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	c, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	new_s, err := h.r.CreateSubscription(c, &s)
	if err != nil {
		l.Error(ctx,
			fmt.Sprintf("Failed to create subscription in DB with error: %s", err.Error()),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(new_s)
}

// UpdateSubscription godoc
// @Summary      Update an existing subscription
// @Description  Modify record attributes for an active subscription. Requires passing the matching entity ID.
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription  body      model.Subscription  true  "Full Subscription Update Parameters"
// @Success      200           {object}  model.Subscription
// @Failure      400           {string}  string "Invalid JSON schema configuration"
// @Failure      404           {string}  string "Target document doesn't exist"
// @Failure      422           {string}  string "Unprocessable data types encountered"
// @Failure      500           {string}  string "Internal modification failure"
// @Router       /subscriptions [put]
func (h *SubscriptionsHandler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	defer func() {
		_, _ = io.Copy(io.Discard, r.Body)
		err := r.Body.Close()
		if err == nil {
			return
		}
		l.Error(ctx,
			fmt.Sprintf("Failed to close body with error: %s", err.Error()),
		)
	}()

	var s m.Subscription
	err := json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		l.Error(ctx,
			fmt.Sprintf("Failed to decode subscription model with error: %s", err.Error()),
		)
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	c, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	updated_s, err := h.r.UpdateSubscription(c, &s)
	if err != nil {
		if errors.Is(err, repo.ErrRecordNotFound) {
			l.Error(ctx,
				fmt.Sprintf("Failed to find subscription in DB for updating with error: %s", err.Error()),
			)
			http.Error(w, "Target document doesn't exist", http.StatusNotFound)
			return
		}
		l.Error(ctx,
			fmt.Sprintf("Failed to update subscription in DB with error: %s", err.Error()),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(updated_s)
}

// DeleteSubscription godoc
// @Summary      Delete a subscription
// @Description  Permanently drop a subscription record from the database cluster by its numeric ID
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id   query     int  true  "Subscription Target ID"
// @Success      244  {string}  string "No Content. Safe deletion accomplished."
// @Failure      400  {string}  string "Missing or invalid lookup parameters"
// @Failure      404  {string}  string "Target entity not found"
// @Router       /subscriptions [delete]
func (h *SubscriptionsHandler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil {
		l.Error(ctx,
			fmt.Sprintf("Failed to parse user_id with error: %s", err.Error()),
		)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	c, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	err = h.r.DeleteSubscription(c, id)
	if err != nil {
		l.Error(ctx, fmt.Sprintf(
			"Failed to delete subscription by user_id: %d with error: %s", id, err.Error()),
		)
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetSubscriptionsSum godoc
// @Summary      Get subscriptions summary report
// @Description  Calculates the total price sum of subscriptions for a certain period of time with mandatory filtering by user ID and subscription name.
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        from              query     string  true  "Start date filter" example(2026-01-01T00:00:00Z)
// @Param        to                query     string  true  "End date filter" example(2026-01-01T00:00:00Z)
// @Param        user_id           query     string  true  "Unique identifier of the target user" example(usr_99)
// @Param        subscription_name query     string  true  "Name or partial name of the subscription service" example(Netflix)
// @Success      200               {object}  model.SubscriptionsSummary
// @Failure      400               {string}  string  "Bad Request - Missing or invalid parameters"
// @Failure      500               {string}  string  "Internal Server Error - Computation failed"
// @Router       /subscriptions/sum [post]
func (h *SubscriptionsHandler) GetSubscriptionsSum(
	w http.ResponseWriter, r *http.Request,
) {
	ctx := r.Context()

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	defer func() {
		_, _ = io.Copy(io.Discard, r.Body)
		err := r.Body.Close()
		if err == nil {
			return
		}
		l.Error(ctx,
			fmt.Sprintf("Failed to close body with error: %s", err.Error()),
		)
	}()

	var s m.SubscriptionsSum
	err := json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		l.Error(ctx, fmt.Sprintf(
			"Failed to decode subscription summary model with error: %s", err.Error()),
		)
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	if s.StartDate.IsZero() {
		errStr := fmt.Sprintf("Invalid StartDate parameter: %s", s.StartDate.GoString())
		l.Error(ctx, errStr)
		http.Error(w, errStr, http.StatusBadRequest)
		return
	}

	if s.EndDate.IsZero() {
		errStr := fmt.Sprintf(
			"Invalid EndDate parameter: %s", s.EndDate.GoString(),
		)
		l.Error(ctx, errStr)
		http.Error(w, errStr, http.StatusBadRequest)
		return
	}

	if s.UserId == uuid.Nil {
		errStr := fmt.Sprintf(
			"Invalid UserId parameter: %s", s.UserId.String(),
		)
		l.Error(ctx, errStr)
		http.Error(w, errStr, http.StatusBadRequest)
		return
	}

	// if s.ServiceName == "" {
	// 	errStr := fmt.Sprintf("Invalid ServiceName parameter: %s", s.ServiceName)
	// 	l.Error(ctx, errStr)
	// 	http.Error(w, errStr, http.StatusBadRequest)
	// 	return
	// }

	if s.StartDate.After(s.EndDate) {
		l.Error(ctx,
			fmt.Sprintf(
				"StartDate: %s has to be earlier than EndDate: %s",
				s.StartDate.GoString(),
				s.EndDate.GoString(),
			),
		)

		http.Error(w,
			"Invalid date range: 'start_date' cannot occur after 'end_date'", http.StatusBadRequest,
		)
		return
	}

	c, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	sum, err := h.r.GetSubscriptionsSum(c, &s)
	if err != nil {
		errStr := fmt.Sprintf(
			"Failed to subscriptions summary with error: %s", err.Error(),
		)
		summaryStr := fmt.Sprintf(
			"UserId : %s , ServiceName: %s , StartDate: %s , EndDate: %s", s.UserId.String(), s.ServiceName, s.StartDate.GoString(), s.EndDate.GoString(),
		)
		l.Error(ctx, errStr, summaryStr)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(sum)
}
