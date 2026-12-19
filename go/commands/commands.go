package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&ExpirePlans{},
	&RedispatchQueued{},
	&LowBalanceNotify{},
	&SettingsImport{},
	&SyncInbox{},
	&PollDLR{},
	&GatewayBalance{},
}
