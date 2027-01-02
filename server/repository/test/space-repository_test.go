package test

import (
	"slices"
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestSpaceGetAllInTimeApprovedField(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	location, space := CreateTestLocationAndSpace(org)

	base := time.Now().Add(1 * time.Hour)
	queryStart := base.Add(-1 * time.Hour)
	queryEnd := base.Add(3 * time.Hour)

	// bookings ordered by enter_time ASC: b1 first, b2 second
	b1 := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: base, Leave: base.Add(1 * time.Hour), Approved: true}
	GetBookingRepository().Create(b1)
	b2 := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: base.Add(1 * time.Hour), Leave: base.Add(2 * time.Hour), Approved: false}
	GetBookingRepository().Create(b2)

	res, err := GetSpaceRepository().GetAllInTime(location.ID, queryStart, queryEnd)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(res))
	CheckTestInt(t, 2, len(res[0].Bookings))
	CheckTestBool(t, true, res[0].Bookings[0].Approved)
	CheckTestBool(t, false, res[0].Bookings[1].Approved)
}

func TestSpaceGetBookingUserIDMapFromToday(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)
	location, space := CreateTestLocationAndSpace(org)

	pastBooking := CreateTestApprovedBooking9To5(user, space, -10)
	futureBooking := CreateTestApprovedBooking9To5(user, space, 10)

	// Without clamping, past bookings are included.
	onSite, err := GetSpaceRepository().GetBookingUserIDMap(org.ID, pastBooking.Enter, pastBooking.Leave, false)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(onSite[location.ID]))

	// With clamping, a window entirely in the past yields no users.
	onSite, err = GetSpaceRepository().GetBookingUserIDMap(org.ID, pastBooking.Enter, pastBooking.Leave, true)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 0, len(onSite[location.ID]))

	// A window reaching from the past into the future is clamped to the
	// start of today and still includes the future booking.
	onSite, err = GetSpaceRepository().GetBookingUserIDMap(org.ID, pastBooking.Enter, futureBooking.Leave, true)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(onSite[location.ID]))

	// Future windows are unaffected by clamping.
	onSite, err = GetSpaceRepository().GetBookingUserIDMap(org.ID, futureBooking.Enter, futureBooking.Leave, true)
	CheckTestIsNil(t, err)
	CheckTestInt(t, 1, len(onSite[location.ID]))
}

func TestSpacesCount(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	l1 := &Location{
		OrganizationID: org.ID,
		Name:           "L1",
	}
	GetLocationRepository().Create(l1)

	s1 := &Space{
		LocationID: l1.ID,
		Name:       "S1",
	}
	GetSpaceRepository().Create(s1)
	s2 := &Space{
		LocationID: l1.ID,
		Name:       "S2",
	}
	GetSpaceRepository().Create(s2)

	res, err := GetSpaceRepository().GetCount(org.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 2, res)
}

func TestSpacesCountMap(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	l1 := &Location{OrganizationID: org.ID, Name: "L1"}
	l2 := &Location{OrganizationID: org.ID, Name: "L2"}
	GetLocationRepository().Create(l1)
	GetLocationRepository().Create(l2)

	GetSpaceRepository().Create(&Space{LocationID: l1.ID, Name: "S1.1"})
	GetSpaceRepository().Create(&Space{LocationID: l1.ID, Name: "S1.2"})
	GetSpaceRepository().Create(&Space{LocationID: l1.ID, Name: "S1.3"})
	GetSpaceRepository().Create(&Space{LocationID: l2.ID, Name: "S2.1"})
	GetSpaceRepository().Create(&Space{LocationID: l2.ID, Name: "S2.2"})

	res, err := GetSpaceRepository().GetTotalCountMap(org.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 2, len(res))
	CheckTestInt(t, 3, res[l1.ID])
	CheckTestInt(t, 2, res[l2.ID])
}

func TestSpacesApproversCRUD(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	l1 := &Location{OrganizationID: org.ID, Name: "L1"}
	GetLocationRepository().Create(l1)
	s1 := &Space{LocationID: l1.ID, Name: "S1"}
	GetSpaceRepository().Create(s1)
	s2 := &Space{LocationID: l1.ID, Name: "S2"}
	GetSpaceRepository().Create(s2)

	g1 := &Group{
		OrganizationID: org.ID,
		Name:           "G1",
	}
	GetGroupRepository().Create(g1)

	g2 := &Group{
		OrganizationID: org.ID,
		Name:           "G2",
	}
	GetGroupRepository().Create(g2)

	list, err := GetSpaceRepository().GetApproverGroupIDs(s1.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 0, len(list))

	err = GetSpaceRepository().AddApprovers(s1, []string{g1.ID, g2.ID})
	CheckTestBool(t, true, err == nil)

	err = GetSpaceRepository().AddApprovers(s2, []string{g2.ID})
	CheckTestBool(t, true, err == nil)

	list, err = GetSpaceRepository().GetApproverGroupIDs(s1.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 2, len(list))
	CheckTestBool(t, true, slices.Contains(list, g1.ID))
	CheckTestBool(t, true, slices.Contains(list, g2.ID))

	list, err = GetSpaceRepository().GetApproverGroupIDs(s2.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(list))
	CheckTestBool(t, true, slices.Contains(list, g2.ID))

	err = GetSpaceRepository().RemoveApprovers(s1, []string{g2.ID})
	CheckTestBool(t, true, err == nil)

	list, err = GetSpaceRepository().GetApproverGroupIDs(s1.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(list))
	CheckTestBool(t, true, slices.Contains(list, g1.ID))

	list, err = GetSpaceRepository().GetApproverGroupIDs(s2.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(list))
	CheckTestBool(t, true, slices.Contains(list, g2.ID))
}

func TestSpacesAllowedBookersCRUD(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")

	l1 := &Location{OrganizationID: org.ID, Name: "L1"}
	GetLocationRepository().Create(l1)
	s1 := &Space{LocationID: l1.ID, Name: "S1"}
	GetSpaceRepository().Create(s1)
	s2 := &Space{LocationID: l1.ID, Name: "S2"}
	GetSpaceRepository().Create(s2)

	g1 := &Group{
		OrganizationID: org.ID,
		Name:           "G1",
	}
	GetGroupRepository().Create(g1)

	g2 := &Group{
		OrganizationID: org.ID,
		Name:           "G2",
	}
	GetGroupRepository().Create(g2)

	list, err := GetSpaceRepository().GetAllowedBookersGroupIDs(s1)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 0, len(list))

	err = GetSpaceRepository().AddAllowedBookers(s1, []string{g1.ID, g2.ID})
	CheckTestBool(t, true, err == nil)

	err = GetSpaceRepository().AddAllowedBookers(s2, []string{g2.ID})
	CheckTestBool(t, true, err == nil)

	list, err = GetSpaceRepository().GetAllowedBookersGroupIDs(s1)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 2, len(list))
	CheckTestBool(t, true, slices.Contains(list, g1.ID))
	CheckTestBool(t, true, slices.Contains(list, g2.ID))

	list, err = GetSpaceRepository().GetAllowedBookersGroupIDs(s2)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(list))
	CheckTestBool(t, true, slices.Contains(list, g2.ID))

	err = GetSpaceRepository().RemoveAllowedBookers(s1, []string{g2.ID})
	CheckTestBool(t, true, err == nil)

	list, err = GetSpaceRepository().GetAllowedBookersGroupIDs(s1)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(list))
	CheckTestBool(t, true, slices.Contains(list, g1.ID))

	list, err = GetSpaceRepository().GetAllowedBookersGroupIDs(s2)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 1, len(list))
	CheckTestBool(t, true, slices.Contains(list, g2.ID))
}

func TestSpaceDeleteCascades(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	location, space := CreateTestLocationAndSpace(org)
	otherSpace := &Space{LocationID: location.ID, Name: "Other"}
	CheckTestIsNil(t, GetSpaceRepository().Create(otherSpace))

	group := &Group{OrganizationID: org.ID, Name: "G1"}
	CheckTestIsNil(t, GetGroupRepository().Create(group))
	CheckTestIsNil(t, GetSpaceRepository().AddApprovers(space, []string{group.ID}))
	CheckTestIsNil(t, GetSpaceRepository().AddAllowedBookers(space, []string{group.ID}))

	attribute := &SpaceAttribute{OrganizationID: org.ID, Label: "Attr", Type: SettingTypeString, SpaceApplicable: true}
	CheckTestIsNil(t, GetSpaceAttributeRepository().Create(attribute))
	CheckTestIsNil(t, GetSpaceAttributeValueRepository().Set(attribute.ID, space.ID, SpaceAttributeValueEntityTypeSpace, "value"))

	base := time.Now().Add(1 * time.Hour)
	booking := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: base, Leave: base.Add(1 * time.Hour)}
	CheckTestIsNil(t, GetBookingRepository().Create(booking))
	otherBooking := &Booking{UserID: user.ID, SpaceID: otherSpace.ID, Enter: base, Leave: base.Add(1 * time.Hour)}
	CheckTestIsNil(t, GetBookingRepository().Create(otherBooking))

	recurringBooking := &RecurringBooking{
		UserID:  user.ID,
		SpaceID: space.ID,
		Enter:   base,
		Leave:   base.Add(1 * time.Hour),
		Subject: "Recurring",
		Cadence: CadenceDaily,
		Details: &CadenceDailyDetails{Cycle: 1},
		End:     base.AddDate(0, 0, 30),
	}
	CheckTestIsNil(t, GetRecurringBookingRepository().Create(recurringBooking))

	pubBooking := &PublicBooking{Name: "Pub", Email: "pub@test.com"}
	CheckTestIsNil(t, GetPublicBookingRepository().Create(pubBooking))
	booking2 := &Booking{SpaceID: space.ID, PublicID: NullUUID(pubBooking.ID), Enter: base.Add(2 * time.Hour), Leave: base.Add(3 * time.Hour)}
	CheckTestIsNil(t, GetBookingRepository().Create(booking2))

	otherPubBooking := &PublicBooking{Name: "OtherPub", Email: "otherpub@test.com"}
	CheckTestIsNil(t, GetPublicBookingRepository().Create(otherPubBooking))
	otherBooking2 := &Booking{SpaceID: otherSpace.ID, PublicID: NullUUID(otherPubBooking.ID), Enter: base.Add(2 * time.Hour), Leave: base.Add(3 * time.Hour)}
	CheckTestIsNil(t, GetBookingRepository().Create(otherBooking2))

	CheckTestIsNil(t, GetSpaceRepository().Delete(space))

	// Dependent data for the deleted space is gone
	_, err := GetBookingRepository().GetOne(booking.ID)
	CheckTestBool(t, true, err != nil)
	_, err = GetRecurringBookingRepository().GetOne(recurringBooking.ID)
	CheckTestBool(t, true, err != nil)
	_, err = GetPublicBookingRepository().GetOne(pubBooking.ID)
	CheckTestBool(t, true, err != nil)
	approvers, err := GetSpaceRepository().GetApproverGroupIDs(space.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 0, len(approvers))
	allowedBookers, err := GetSpaceRepository().GetAllowedBookersGroupIDs(space)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 0, len(allowedBookers))
	attrValues, err := GetSpaceAttributeValueRepository().GetAllForEntity(space.ID, SpaceAttributeValueEntityTypeSpace)
	CheckTestBool(t, true, err == nil)
	CheckTestInt(t, 0, len(attrValues))

	// Data belonging to other spaces is untouched
	_, err = GetBookingRepository().GetOne(otherBooking.ID)
	CheckTestIsNil(t, err)
	_, err = GetSpaceRepository().GetOne(otherSpace.ID)
	CheckTestIsNil(t, err)
	_, err = GetPublicBookingRepository().GetOne(otherPubBooking.ID)
	CheckTestIsNil(t, err)
}

func TestSpaceSchemaUpgrade61RemovesOrphanedGroupAssignments(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	location, space := CreateTestLocationAndSpace(org)
	group := CreateTestGroup(org, nil)
	orphanID := "00000000-0000-4000-8000-000000000001"
	tables := []string{"spaces_approvers", "spaces_allowed_bookers", "locations_allowed_bookers"}
	for _, table := range tables {
		// Constraints exist after the initial upgrade; drop them to seed orphans
		_, err := GetDatabase().DB().Exec("ALTER TABLE " + table + " DROP CONSTRAINT IF EXISTS fk_" + table + "_group")
		CheckTestBool(t, true, err == nil)
		ownerColumn, ownerID := "space_id", space.ID
		if table == "locations_allowed_bookers" {
			ownerColumn, ownerID = "location_id", location.ID
		}
		for _, groupID := range []string{group.ID, orphanID} {
			_, err = GetDatabase().DB().Exec("INSERT INTO "+table+" ("+ownerColumn+", group_id) VALUES ($1, $2)", ownerID, groupID)
			CheckTestBool(t, true, err == nil)
		}
	}

	GetSpaceRepository().RunSchemaUpgrade(60, 61)

	for _, table := range tables {
		var count, orphans int
		err := GetDatabase().DB().QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count)
		CheckTestBool(t, true, err == nil)
		CheckTestInt(t, 1, count)
		err = GetDatabase().DB().QueryRow("SELECT COUNT(*) FROM "+table+" WHERE group_id = $1", orphanID).Scan(&orphans)
		CheckTestBool(t, true, err == nil)
		CheckTestInt(t, 0, orphans)
	}

	// Assignments can no longer reference a missing group, and deleting a group cascades
	err := GetSpaceRepository().AddApprovers(space, []string{orphanID})
	CheckTestBool(t, false, err == nil)
	_, err = GetDatabase().DB().Exec("DELETE FROM groups WHERE id = $1", group.ID)
	CheckTestBool(t, true, err == nil)
	for _, table := range tables {
		var count int
		err := GetDatabase().DB().QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count)
		CheckTestBool(t, true, err == nil)
		CheckTestInt(t, 0, count)
	}
}
