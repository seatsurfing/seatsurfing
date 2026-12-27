package test

import (
	"errors"
	"sync"
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestUsersUpdateKeepingStatusKeepsConcurrentDisable(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	stale, _ := GetUserRepository().GetOne(user.ID)

	banExpiry := time.Now().Add(time.Hour)
	user.Disabled = true
	user.BanExpiry = &banExpiry
	if err := GetUserRepository().Update(user); err != nil {
		t.Fatal(err)
	}

	stale.Lastname = "Renamed"
	if err := GetUserRepository().UpdateKeepingStatus(stale); err != nil {
		t.Fatal(err)
	}
	after, _ := GetUserRepository().GetOne(user.ID)
	CheckTestString(t, "Renamed", after.Lastname)
	CheckTestBool(t, true, after.Disabled)
	CheckTestBool(t, true, after.BanExpiry != nil)
}

func TestUsersDisableRollsBackIfSessionsCannotBeDeleted(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	CreateTestUserOrgAdmin(org)
	user := CreateTestUserInOrg(org)
	session := &Session{UserID: user.ID, Created: time.Now()}
	if err := GetSessionRepository().Create(session); err != nil {
		t.Fatal(err)
	}
	db := GetDatabase().DB()
	if _, err := db.Exec("CREATE FUNCTION test_block_delete() RETURNS trigger AS $$ BEGIN RAISE EXCEPTION 'blocked'; END $$ LANGUAGE plpgsql; " +
		"CREATE TRIGGER test_block_delete BEFORE DELETE ON sessions FOR EACH ROW EXECUTE FUNCTION test_block_delete()"); err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DROP TRIGGER test_block_delete ON sessions; DROP FUNCTION test_block_delete()")

	CheckTestBool(t, true, GetUserRepository().SetDisabled(user, true) != nil)
	user.Disabled = true
	CheckTestBool(t, true, GetUserRepository().Update(user) != nil)

	after, _ := GetUserRepository().GetOne(user.ID)
	CheckTestBool(t, false, after.Disabled)
}

func TestUsersConcurrentDisablesKeepAnAdmin(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	for round := 0; round < 10; round++ {
		admins := []*User{CreateTestUserOrgAdmin(org), CreateTestUserOrgAdmin(org)}
		var wg sync.WaitGroup
		errs := make([]error, len(admins))
		start := make(chan struct{})
		for i := range admins {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				errs[i] = GetUserRepository().SetDisabled(admins[i], true)
			}()
		}
		close(start)
		wg.Wait()

		refused := 0
		for _, err := range errs {
			if errors.Is(err, ErrNoActiveAdmin) {
				refused++
			} else if err != nil {
				t.Fatal(err)
			}
		}
		CheckTestInt(t, 1, refused)
		for _, a := range admins {
			if err := GetUserRepository().Delete(a); err != nil {
				t.Fatal(err)
			}
		}
	}
}
