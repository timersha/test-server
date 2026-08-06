package model

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          int64     `json:"id"`
	ServiceName string    `json:"service_name"`
	Price       float64   `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
}

type CreateSubscription struct {
	ServiceName string    `json:"service_name"`
	Price       int64     `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
}

type SubscriptionsSum struct {
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	UserId      uuid.UUID `json:"user_id"`
	ServiceName string    `json:"service_name"`
}

type SubscriptionsSummary struct {
	Sum           int64          `json:"sum"`
	Subscriptions []Subscription `json:"Subscriptions"`
}
