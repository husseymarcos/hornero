package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&RefreshRates{},
	&OwnerInvite{},
	&PersistCharges{},
	&ImportData{},
	&PushKeys{},
}
