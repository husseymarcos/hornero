package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/push"
)

type Services struct {
	Push           push.Sender
	VAPIDPublicKey string
}

func New(env *config.Env, app *laravel.App) Services {
	publicKey := env.String("VAPID_PUBLIC_KEY")
	privateKey := env.String("VAPID_PRIVATE_KEY")
	subject := env.String("VAPID_SUBJECT", "hola@example.com")

	return Services{
		Push:           push.NewClient(publicKey, privateKey, subject, app.Config().App.Env == config.Testing),
		VAPIDPublicKey: publicKey,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
