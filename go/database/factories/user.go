package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		Role:            models.RoleCustomer,
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func Admin(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleAdmin
}

// WithBalance gives the user a prepaid balance in paisa.
func WithBalance(paisa int64) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.BalancePaisa = paisa
	}
}
