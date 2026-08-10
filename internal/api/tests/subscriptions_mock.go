package api_test

import (
	"context"
	m "stackbridge/internal/model"
)

type SubscriptionsRepositoryMock struct {
	GetSubscriptionsSumFn func(ctx context.Context, s *m.SubscriptionsSum) (*m.SubscriptionsSummary, error)
}

func (r *SubscriptionsRepositoryMock) GetSubscription(
	ctx context.Context, id int64,
) (*m.Subscription, error) {
	return nil, nil
}

func (r *SubscriptionsRepositoryMock) GetSubscriptions(
	ctx context.Context, limit, offset int,
) ([]m.Subscription, error) {
	return nil, nil
}

func (r *SubscriptionsRepositoryMock) CreateSubscription(
	ctx context.Context, info *m.CreateSubscription,
) (*m.Subscription, error) {
	return nil, nil
}

func (r *SubscriptionsRepositoryMock) UpdateSubscription(
	ctx context.Context, info *m.Subscription,
) (*m.Subscription, error) {
	return nil, nil
}

func (r *SubscriptionsRepositoryMock) DeleteSubscription(ctx context.Context, id int64) error {
	return nil
}

func (r *SubscriptionsRepositoryMock) GetSubscriptionsSum(
	ctx context.Context, data *m.SubscriptionsSum,
) (*m.SubscriptionsSummary, error) {
	return r.GetSubscriptionsSumFn(ctx, data)
}
