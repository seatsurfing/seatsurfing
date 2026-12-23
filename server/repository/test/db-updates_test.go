package test

import (
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

// Schema version 73 was released to main without the auth_reservations table,
// so upgrading from it has to create the table.
func TestDBUpdatesCreateAuthReservationsFromVersion73(t *testing.T) {
	ClearTestDB()
	if _, err := GetDatabase().DB().Exec("DROP TABLE IF EXISTS auth_reservations"); err != nil {
		t.Fatal(err)
	}
	if err := GetSettingsRepository().SetGlobal(SettingDatabaseVersion.Name, "73"); err != nil {
		t.Fatal(err)
	}

	RunDBSchemaUpdates()

	var exists bool
	if err := GetDatabase().DB().QueryRow("SELECT to_regclass('auth_reservations') IS NOT NULL").Scan(&exists); err != nil {
		t.Fatal(err)
	}
	CheckTestBool(t, true, exists)
}
