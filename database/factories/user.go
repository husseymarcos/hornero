package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:           fake.Name(),
		WebAuthnHandle: fake.Alphanumeric(32),
	}
})
