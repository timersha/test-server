package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"stackbridge/internal/logger"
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

type SubscriptionsHandler struct {
	r *repo.SubscriptionsRepository
}

func NewSubscriptionsHandler(repo *repo.SubscriptionsRepository) *SubscriptionsHandler {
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
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	c, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	s, err := h.r.GetSubscription(c, id)
	if err != nil {
		if errors.Is(err, repo.ErrRecordNotFound) {
			http.Error(w, "Subscription not found", http.StatusNotFound)
			return
		}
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
	limit, err := strconv.ParseInt(query.Get("limit"), 10, 64)
	offset, err := strconv.ParseInt(query.Get("offset"), 10, 64)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	c, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	s, err := h.r.GetSubscriptions(c, int(limit), int(offset))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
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
			logger.Error(ctx, err)
		}
	}()

	var s m.CreateSubscription
	err := json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	c, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	new_s, err := h.r.CreateSubscription(c, &s)
	if err != nil {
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
		if err != nil {
			logger.Error(ctx, err)
		}
	}()

	var s m.Subscription
	err := json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	c, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	updated_s, err := h.r.UpdateSubscription(c, &s)
	if err != nil {
		if errors.Is(err, repo.ErrRecordNotFound) {
			http.Error(w, "Target document doesn't exist", http.StatusNotFound)
			return
		}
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
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	c, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	err = h.r.DeleteSubscription(c, id)
	if err != nil {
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
		if err != nil {
			logger.Error(ctx, err)
		}
	}()

	var s m.SubscriptionsSum
	err := json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	if s.StartDate.IsZero() || s.EndDate.IsZero() || s.UserId == uuid.Nil || s.ServiceName == "" {
		http.Error(w, "Missing parameters: 'from', 'to', 'user_id', and 'subscription_name' are all mandatory", http.StatusBadRequest)
		return
	}

	// _, err = time.Parse("2006-01-02", s.StartDate.String())
	// if err != nil {
	// 	http.Error(w, "Invalid 'from' date format. Use YYYY-MM-DD", http.StatusBadRequest)
	// 	return
	// }

	// _, err = time.Parse("2006-01-02", s.EndDate.String())
	// if err != nil {
	// 	http.Error(w, "Invalid 'to' date format. Use YYYY-MM-DD", http.StatusBadRequest)
	// 	return
	// }

	c, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	sum, err := h.r.GetSubscriptionsSum(c, &s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(sum)
}
