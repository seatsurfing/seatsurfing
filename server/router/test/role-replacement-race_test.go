package test

import (
	"bytes"
	"net/http"
	"sync"
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/router"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

// raceAttempts stays well below the default rate limit of 250 requests.
const raceAttempts = 100

// runWhileRewriting keeps calling rewrite in the background while attempt runs
// repeatedly, stopping at the first attempt which returns false.
func runWhileRewriting(rewrite func(), attempt func() bool) {
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				rewrite()
			}
		}
	}()
	for i := 0; i < raceAttempts; i++ {
		if !attempt() {
			break
		}
	}
	close(stop)
	wg.Wait()
}

func createTestUsersDelegate(org *Organization) *User {
	user := CreateTestUserInOrg(org)
	role := CreateTestRole(org, "User Manager", map[Permission]PermissionLevel{PermissionUsers: PermissionLevelAdmin})
	if err := GetUserRoleRepository().Add(user.ID, role.ID, RoleAssignmentSourceManual); err != nil {
		panic(err)
	}
	return user
}

// A delegated user administrator must never be able to set the password of a
// more privileged account, not even while that account's identity provider
// login is rewriting its roles.
func TestSetPasswordDuringIdPReconciliation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	provider := createTestAuthProvider(org, "groups")
	adminRole, err := GetRoleRepository().GetByName(org.ID, RoleNameOrgAdmin)
	if err != nil {
		t.Fatal(err)
	}
	addMapping(provider, "/admins", AuthProviderMappingTargetRole, adminRole.ID)
	victim := CreateTestUserInOrg(org)
	ReconcileUserFromIdP(victim, provider, []string{"/admins"})
	attacker := createTestUsersDelegate(org)
	login := LoginTestUser(attacker.ID)

	runWhileRewriting(func() {
		ReconcileUserFromIdP(victim, provider, []string{"/admins"})
	}, func() bool {
		payload := `{"password":"Attacker!pass1"}`
		req := NewHTTPRequest("PUT", "/user/"+victim.ID+"/password", login.UserID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		if res.Code != http.StatusBadRequest && res.Code != http.StatusForbidden {
			t.Errorf("Expected the request to be refused, got %d", res.Code)
			return false
		}
		return true
	})
}

// The same must hold while an administrator saves the role which makes the
// target more privileged than the caller.
func TestSetPasswordDuringRoleUpdate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	role := CreateTestRole(org, "Group Manager", map[Permission]PermissionLevel{PermissionGroups: PermissionLevelAdmin})
	victim := CreateTestUserInOrg(org)
	if err := GetUserRoleRepository().Add(victim.ID, role.ID, RoleAssignmentSourceManual); err != nil {
		t.Fatal(err)
	}
	attacker := createTestUsersDelegate(org)
	login := LoginTestUser(attacker.ID)

	runWhileRewriting(func() {
		if err := GetRoleRepository().Update(role); err != nil {
			t.Error(err)
		}
	}, func() bool {
		payload := `{"password":"Attacker!pass1"}`
		req := NewHTTPRequest("PUT", "/user/"+victim.ID+"/password", login.UserID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		if res.Code != http.StatusBadRequest && res.Code != http.StatusForbidden {
			t.Errorf("Expected the request to be refused, got %d", res.Code)
			return false
		}
		return true
	})
}

// A login which happens while the provider's mappings are being saved must not
// see them half-written and revoke the roles they grant, which would leave the
// account unprivileged until its next login.
func TestIdPReconciliationDuringMappingUpdate(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	login := LoginTestUser(admin.ID)
	provider := createTestAuthProvider(org, "groups")
	role := CreateTestRole(org, "Mapped", map[Permission]PermissionLevel{PermissionGroups: PermissionLevelRead})
	addMapping(provider, "/eng", AuthProviderMappingTargetRole, role.ID)
	user := CreateTestUserInOrg(org)
	payload := `{"mappings":[{"claimValue":"/eng","targetType":"role","targetId":"` + role.ID + `"}]}`

	writes := 0
	runWhileRewriting(func() {
		if writes++; writes > raceAttempts {
			return
		}
		req := NewHTTPRequest("PUT", "/auth-provider/"+provider.ID+"/mapping", login.UserID, bytes.NewBufferString(payload))
		res := ExecuteTestRequest(req)
		CheckTestResponseCode(t, http.StatusNoContent, res.Code)
	}, func() bool {
		ReconcileUserFromIdP(user, provider, []string{"/eng"})
		roleIDs, err := GetUserRoleRepository().GetRoleIDsForUser(user.ID)
		if err != nil || len(roleIDs) != 1 {
			t.Errorf("Expected the mapped role to be kept, got %v (%v)", roleIDs, err)
			return false
		}
		return true
	})
}
