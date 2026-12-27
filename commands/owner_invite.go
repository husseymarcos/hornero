package commands

import (
	"context"

	"go.laravel.com/console"

	"app/access"
)

type OwnerInvite struct{}

func (*OwnerInvite) Name() string { return "owner:invite" }
func (*OwnerInvite) Description() string {
	return "Crear la persona dueña e imprimir un enlace de invitación de un solo uso"
}

func (*OwnerInvite) Run(ctx context.Context, c *console.Console) error {
	_, token, err := access.InviteOwner(ctx)
	if err != nil {
		return err
	}
	c.Line(access.InviteLink(ctx, token))

	return nil
}
