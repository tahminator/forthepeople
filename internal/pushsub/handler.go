package pushsub

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type PushConfig struct {
	Enabled   bool    `json:"enabled" doc:"Whether the server can send push notifications"`
	PublicKey *string `json:"publicKey" doc:"VAPID public key for PushManager.subscribe; null when push is disabled"`
}

type PushSubscriptionKeys struct {
	P256DH string `json:"p256dh" minLength:"1" maxLength:"200"`
	Auth   string `json:"auth" minLength:"1" maxLength:"200"`
}

type PutPushSubscriptionBody struct {
	Endpoint string               `json:"endpoint" pattern:"^https://" maxLength:"2048" doc:"Push service endpoint from PushSubscription.toJSON()"`
	Keys     PushSubscriptionKeys `json:"keys"`
}

type TestPush struct {
	SendAt time.Time `json:"sendAt" doc:"When the test notification will be sent"`
}

type PushConfigOutput struct {
	Body PushConfig
}

type PutPushSubscriptionInput struct {
	Body PutPushSubscriptionBody
}

type DeletePushSubscriptionInput struct {
	Endpoint string `query:"endpoint" required:"true" minLength:"1" maxLength:"2048" doc:"Endpoint of the subscription to remove"`
}

type TestPushOutput struct {
	Body TestPush
}

type Handler struct {
	push *Service
}

func NewHandler(pushService *Service) *Handler {
	return &Handler{push: pushService}
}

func (h *Handler) Register(api huma.API) {
	tags := []string{"push"}

	huma.Register(api, huma.Operation{
		OperationID: "get-push-config",
		Method:      http.MethodGet,
		Path:        "/push/config",
		Summary:     "Whether push notifications are available and the key to subscribe with",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.config)

	huma.Register(api, huma.Operation{
		OperationID:   "put-push-subscription",
		Method:        http.MethodPut,
		Path:          "/push/subscriptions",
		Summary:       "Save this device's push subscription for the signed-in user",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.subscribe)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-push-subscription",
		Method:        http.MethodDelete,
		Path:          "/push/subscriptions",
		Summary:       "Remove a push subscription of the signed-in user",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.unsubscribe)

	huma.Register(api, huma.Operation{
		OperationID:   "send-test-push",
		Method:        http.MethodPost,
		Path:          "/push/test",
		Summary:       "Send a test notification to every device of the signed-in user in 10 seconds",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusAccepted,
	}, h.sendTest)
}

func (h *Handler) config(context.Context, *struct{}) (*PushConfigOutput, error) {
	config := PushConfig{Enabled: h.push.Enabled()}

	if config.Enabled {
		config.PublicKey = new(h.push.PublicKey())
	}

	return &PushConfigOutput{Body: config}, nil
}

func (h *Handler) subscribe(ctx context.Context, input *PutPushSubscriptionInput) (*struct{}, error) {
	subscription := Subscription{
		Endpoint: input.Body.Endpoint,
		P256DH:   input.Body.Keys.P256DH,
		Auth:     input.Body.Keys.Auth,
	}

	if err := h.push.Subscribe(ctx, users.Current(ctx).ID, subscription); err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return nil, nil
}

func (h *Handler) unsubscribe(ctx context.Context, input *DeletePushSubscriptionInput) (*struct{}, error) {
	if err := h.push.Unsubscribe(ctx, users.Current(ctx).ID, input.Endpoint); err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return nil, nil
}

func (h *Handler) sendTest(ctx context.Context, _ *struct{}) (*TestPushOutput, error) {
	sendAt, err := h.push.ScheduleTest(ctx, users.Current(ctx).ID)
	if errors.Is(err, errs.ErrThrottled) {
		return nil, httpkit.Throttled(err, "A test notification was sent recently.")
	}

	if err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return &TestPushOutput{Body: TestPush{SendAt: sendAt}}, nil
}
