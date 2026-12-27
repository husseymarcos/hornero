package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_26_143000_create_rates_table", Run: createRatesTable},
	{Name: "2026_12_27_001817_create_passkeys_table", Run: createPasskeysTable},
	{Name: "2026_12_27_001818_create_owner_invites_table", Run: createOwnerInvitesTable},
	{Name: "2026_12_27_001819_create_webauthn_challenges_table", Run: createWebAuthnChallengesTable},
	{Name: "2026_12_27_005251_create_settings_table", Run: createSettingsTable},
	{Name: "2026_12_27_005252_create_payment_methods_table", Run: createPaymentMethodsTable},
	{Name: "2026_12_27_020534_create_payments_table", Run: createPaymentsTable},
	{Name: "2026_12_27_020535_create_charges_table", Run: createChargesTable},
	{Name: "2026_12_27_024700_add_charge_history_to_charges_table", Run: addChargeHistoryToChargesTable},
	{Name: "2026_12_27_041721_add_notification_settings_to_settings_table", Run: addNotificationSettingsToSettingsTable},
	{Name: "2026_12_27_041722_add_notification_preferences_to_payments_table", Run: addNotificationPreferencesToPaymentsTable},
	{Name: "2026_12_27_041723_create_push_subscriptions_table", Run: createPushSubscriptionsTable},
	{Name: "2026_12_27_041724_create_push_deliveries_table", Run: createPushDeliveriesTable},
}
