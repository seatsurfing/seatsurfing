package test

import (
	"slices"
	"sync"
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

// checkNeverPartial calls replace over and over while reading in parallel:
// a reader must see the complete set before or after a replacement, never the
// state in between.
func checkNeverPartial(t *testing.T, expected int, replace func() error, count func() (int, error)) {
	t.Helper()
	if err := replace(); err != nil {
		t.Fatal(err)
	}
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
				if err := replace(); err != nil {
					t.Error(err)
					return
				}
			}
		}
	}()
	for i := 0; i < 1000; i++ {
		n, err := count()
		if err != nil {
			t.Error(err)
			break
		}
		if n != expected {
			t.Errorf("Expected %d entries, got %d on read %d", expected, n, i)
			break
		}
	}
	close(stop)
	wg.Wait()
}

func TestSetRolesForUserIsAtomic(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	role := CreateTestRole(org, "A", map[Permission]PermissionLevel{PermissionGroups: PermissionLevelRead})

	checkNeverPartial(t, 1, func() error {
		return GetUserRoleRepository().SetRolesForUser(user.ID, []string{role.ID}, RoleAssignmentSourceOIDC)
	}, func() (int, error) {
		roleIDs, err := GetUserRoleRepository().GetRoleIDsForUser(user.ID)
		return len(roleIDs), err
	})
}

// A failed replacement must leave the previous assignments in place.
func TestSetRolesForUserRollsBackOnError(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	role := CreateTestRole(org, "A", map[Permission]PermissionLevel{PermissionGroups: PermissionLevelRead})
	if err := GetUserRoleRepository().SetRolesForUser(user.ID, []string{role.ID}, RoleAssignmentSourceOIDC); err != nil {
		t.Fatal(err)
	}

	err := GetUserRoleRepository().SetRolesForUser(user.ID, []string{"not-a-uuid"}, RoleAssignmentSourceOIDC)
	CheckTestBool(t, true, err != nil)

	roleIDs, err := GetUserRoleRepository().GetRoleIDsForUser(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, len(roleIDs))
}

// Two logins reporting different roles at the same time must not leave the
// user holding both sets.
func TestSetRolesForUserConcurrentWriters(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	roleA := CreateTestRole(org, "A", map[Permission]PermissionLevel{PermissionGroups: PermissionLevelRead})
	roleB := CreateTestRole(org, "B", map[Permission]PermissionLevel{PermissionGroups: PermissionLevelRead})

	for i := 0; i < 200; i++ {
		var wg sync.WaitGroup
		for _, roleID := range []string{roleA.ID, roleB.ID} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := GetUserRoleRepository().SetRolesForUser(user.ID, []string{roleID}, RoleAssignmentSourceOIDC); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		roleIDs, err := GetUserRoleRepository().GetRoleIDsForUser(user.ID)
		if err != nil {
			t.Fatal(err)
		}
		if len(roleIDs) != 1 || !slices.Contains([]string{roleA.ID, roleB.ID}, roleIDs[0]) {
			t.Fatalf("Expected exactly one of the two roles, got %v on round %d", roleIDs, i)
		}
	}
}

func TestRoleUpdatePermissionsIsAtomic(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	role := CreateTestRole(org, "A", map[Permission]PermissionLevel{PermissionGroups: PermissionLevelRead})

	checkNeverPartial(t, 1, func() error {
		return GetRoleRepository().Update(role)
	}, func() (int, error) {
		e, err := GetRoleRepository().GetOne(role.ID)
		if err != nil {
			return 0, err
		}
		return len(e.Permissions), nil
	})
}

func TestSetMembershipsForUserIsAtomic(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	group := &Group{OrganizationID: org.ID, Name: "A"}
	if err := GetGroupRepository().Create(group); err != nil {
		t.Fatal(err)
	}

	checkNeverPartial(t, 1, func() error {
		return GetGroupRepository().SetMembershipsForUser(user.ID, []string{group.ID}, RoleAssignmentSourceOIDC)
	}, func() (int, error) {
		groups, err := GetGroupRepository().GetAllWhereUserIsMember(user.ID)
		return len(groups), err
	})
}

func createMappingTestProvider(t *testing.T, org *Organization) *AuthProvider {
	t.Helper()
	provider := &AuthProvider{OrganizationID: org.ID, Name: "Test"}
	if err := GetAuthProviderRepository().Create(provider); err != nil {
		t.Fatal(err)
	}
	return provider
}

func testRoleMappings(claimValues ...string) []*AuthProviderMapping {
	var result []*AuthProviderMapping
	for _, claimValue := range claimValues {
		result = append(result, &AuthProviderMapping{
			ClaimValue: claimValue,
			TargetType: AuthProviderMappingTargetRole,
			TargetID:   "00000000-0000-0000-0000-000000000001",
		})
	}
	return result
}

func getMappingClaimValues(t *testing.T, providerID string) []string {
	t.Helper()
	mappings, err := GetAuthProviderMappingRepository().GetAll(providerID)
	if err != nil {
		t.Fatal(err)
	}
	var result []string
	for _, m := range mappings {
		result = append(result, m.ClaimValue)
	}
	return result
}

// Two administrators saving different mappings at the same time must not leave
// the provider with both sets.
func TestReplaceAuthProviderMappingsConcurrentWriters(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	provider := createMappingTestProvider(t, org)
	sets := [][]string{{"a1", "a2"}, {"b1", "b2"}}

	for i := 0; i < 200; i++ {
		var wg sync.WaitGroup
		for _, set := range sets {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := GetAuthProviderMappingRepository().ReplaceForProvider(provider.ID, testRoleMappings(set...)); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		claimValues := getMappingClaimValues(t, provider.ID)
		if !slices.Equal(claimValues, sets[0]) && !slices.Equal(claimValues, sets[1]) {
			t.Fatalf("Expected exactly one of the two sets, got %v on round %d", claimValues, i)
		}
	}
}

// A replacement failing part-way must leave the previous mappings in place.
func TestReplaceAuthProviderMappingsRollsBackOnError(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	provider := createMappingTestProvider(t, org)
	if err := GetAuthProviderMappingRepository().ReplaceForProvider(provider.ID, testRoleMappings("a1", "a2")); err != nil {
		t.Fatal(err)
	}

	mappings := testRoleMappings("b1", "b2")
	mappings[1].TargetID = "not-a-uuid"
	err := GetAuthProviderMappingRepository().ReplaceForProvider(provider.ID, mappings)
	CheckTestBool(t, true, err != nil)

	CheckTestBool(t, true, slices.Equal(getMappingClaimValues(t, provider.ID), []string{"a1", "a2"}))
}
