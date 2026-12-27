package test

import (
	"sync"
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestIndividualSpaceApproversPersistenceAndDeletion(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	other := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	group := CreateTestGroup(org, user)
	repo := GetSpaceRepository()
	CheckTestIsNil(t, repo.AddApprovers(space, []string{group.ID}))
	// Applying the migration to an existing schema preserves group assignments.
	repo.RunSchemaUpgrade(73, 74)
	repo.RunSchemaUpgrade(73, 74)
	groups, err := repo.GetApproverGroupIDs(space.ID)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(groups))
	CheckTestIsNil(t, repo.ReplaceApprovers(org.ID, space.ID, nil, []string{user.ID, other.ID}))
	CheckTestIsNil(t, repo.ReplaceApprovers(org.ID, space.ID, []string{}, nil))
	assignments, err := repo.GetUserApproversForSpaces(org.ID, []string{space.ID})
	CheckTestIsNil(t, err)
	CheckTestInt(t, 2, len(assignments))
	// Foreign keys remove assignments when either endpoint is deleted.
	CheckTestIsNil(t, GetUserRepository().Delete(user))
	assignments, err = repo.GetUserApproversForSpaces(org.ID, []string{space.ID})
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(assignments))
	CheckTestIsNil(t, repo.Delete(space))
	var count int
	CheckTestIsNil(t, GetDatabase().DB().QueryRow("SELECT count(*) FROM spaces_user_approvers WHERE user_id = $1", other.ID).Scan(&count))
	CheckTestInt(t, 0, count)
}

func TestIndividualSpaceApproversReplacementRollsBack(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	other := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	group := CreateTestGroup(org, user)
	repo := GetSpaceRepository()
	CheckTestIsNil(t, repo.ReplaceApprovers(org.ID, space.ID, []string{group.ID}, []string{user.ID}))
	// Force an insertion failure after the group relationship has been replaced.
	_, err := GetDatabase().DB().Exec(`CREATE FUNCTION reject_test_approver() RETURNS trigger AS $$
 BEGIN RAISE EXCEPTION 'test insertion failure'; END; $$ LANGUAGE plpgsql;
 CREATE TRIGGER reject_test_approver BEFORE INSERT ON spaces_user_approvers FOR EACH ROW EXECUTE FUNCTION reject_test_approver()`)
	CheckTestIsNil(t, err)
	defer func() {
		GetDatabase().DB().Exec("DROP TRIGGER reject_test_approver ON spaces_user_approvers; DROP FUNCTION reject_test_approver()")
	}()
	CheckTestBool(t, true, repo.ReplaceApprovers(org.ID, space.ID, []string{}, []string{other.ID}) != nil)
	groups, err := repo.GetApproverGroupIDs(space.ID)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(groups))
	users, err := repo.GetUserApproversForSpaces(org.ID, []string{space.ID})
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(users))
	CheckTestString(t, user.ID, users[0].UserID)
	originalName := space.Name
	space.Name = "Must roll back"
	CheckTestBool(t, true, repo.SaveWithApprovers(org.ID, space, []string{}, []string{other.ID}) != nil)
	saved, err := repo.GetOne(space.ID)
	CheckTestIsNil(t, err)
	CheckTestString(t, originalName, saved.Name)
	newSpace := *space
	newSpace.ID = ""
	CheckTestBool(t, true, repo.SaveWithApprovers(org.ID, &newSpace, nil, []string{other.ID}) != nil)
	_, err = repo.GetOne(newSpace.ID)
	CheckTestBool(t, true, err != nil)
}

func TestIndividualSpaceApproversOrganizationDeletion(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	_, space := CreateTestLocationAndSpace(org)
	CheckTestIsNil(t, GetSpaceRepository().ReplaceApprovers(org.ID, space.ID, nil, []string{user.ID}))
	CheckTestIsNil(t, GetOrganizationRepository().Delete(org))
	var count int
	CheckTestIsNil(t, GetDatabase().DB().QueryRow("SELECT count(*) FROM spaces_user_approvers WHERE space_id = $1", space.ID).Scan(&count))
	CheckTestInt(t, 0, count)
}

// Cross-organization rows cannot be written even by direct repository callers.
func TestIndividualSpaceApproversRepositoryOrgIsolation(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	other := CreateTestOrg("other.com")
	user := CreateTestUserInOrg(other)
	_, space := CreateTestLocationAndSpace(org)
	CheckTestBool(t, true, GetSpaceRepository().ReplaceApprovers(org.ID, space.ID, nil, []string{user.ID}) != nil)
	CheckTestBool(t, true, GetSpaceRepository().ReplaceApprovers(other.ID, space.ID, nil, []string{user.ID}) != nil)
	// Protect limited pending lists even if a corrupt relationship is inserted.
	_, err := GetDatabase().DB().Exec("INSERT INTO spaces_user_approvers VALUES ($1, $2)", space.ID, user.ID)
	CheckTestIsNil(t, err)
	booker := CreateTestUserInOrg(org)
	CreateTestBooking9To5(booker, space, 1)
	list, err := GetBookingRepository().GetBookingsRequiringApproval(user.ID)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, len(list))
	count, err := GetBookingRepository().GetBookingsCountRequiringApproval(user.ID)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, count)
}

func TestIndividualSpaceApproversConcurrentReplacement(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	first := CreateTestUserInOrg(org)
	second := CreateTestUserInOrg(org)
	firstGroup := CreateTestGroup(org, first)
	secondGroup := CreateTestGroup(org, second)
	_, space := CreateTestLocationAndSpace(org)
	var wg sync.WaitGroup
	errors := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			group, user := firstGroup.ID, first.ID
			if i%2 == 1 {
				group, user = secondGroup.ID, second.ID
			}
			errors <- GetSpaceRepository().ReplaceApprovers(org.ID, space.ID, []string{group}, []string{user})
		}(i)
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		CheckTestIsNil(t, err)
	}
	groups, err := GetSpaceRepository().GetApproverGroupIDs(space.ID)
	CheckTestIsNil(t, err)
	users, err := GetSpaceRepository().GetUserApproversForSpaces(org.ID, []string{space.ID})
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(groups))
	CheckTestInt(t, 1, len(users))
	CheckTestBool(t, true, (groups[0] == firstGroup.ID && users[0].UserID == first.ID) || (groups[0] == secondGroup.ID && users[0].UserID == second.ID))
}
