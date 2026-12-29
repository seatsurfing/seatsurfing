package test

import (
	"slices"
	"strings"
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

// serviceTestSlot returns wall-clock times on a Monday far enough in the
// future to be bookable.
func serviceTestSlot(dayOffset, fromHour, toHour int) (time.Time, time.Time) {
	base := time.Date(2030, 9, 2+dayOffset, 0, 0, 0, 0, time.UTC)
	return base.Add(time.Duration(fromHour) * time.Hour), base.Add(time.Duration(toHour) * time.Hour)
}

func setupServiceTest(t *testing.T) (*Organization, *User, *Location, *Space) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	GetSettingsRepository().Set(org.ID, SettingMaxDaysInAdvance.Name, "5000")
	user := CreateTestUserInOrg(org)
	location, space := CreateTestLocationAndSpace(org)
	return org, user, location, space
}

func TestBookingServiceCreateBooking(t *testing.T) {
	_, user, _, space := setupServiceTest(t)
	created := make(chan string, 1)
	svc := GetBookingService()
	svc.SetOnCreated(func(e *Booking) { created <- e.ID })
	defer svc.SetOnCreated(nil)

	enter, leave := serviceTestSlot(0, 8, 17)
	e, bErr := svc.CreateBooking(user, &BookingInput{SpaceID: space.ID, Subject: "Focus", Enter: enter, Leave: leave})
	if bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	CheckStringNotEmpty(t, e.ID)
	CheckTestString(t, user.ID, e.UserID)
	CheckTestBool(t, true, e.Approved)
	select {
	case id := <-created:
		CheckTestString(t, e.ID, id)
	case <-time.After(5 * time.Second):
		t.Fatal("OnCreated was not called")
	}

	_, bErr = svc.CreateBooking(user, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave})
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorConflict)
	CheckTestInt(t, BookingCodeSlotConflict, bErr.Code)

	list, err := svc.GetUpcomingBookingsForUser(user)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestInt(t, 1, len(list))
}

func TestBookingServiceCreateBookingInvalidInput(t *testing.T) {
	_, user, _, space := setupServiceTest(t)
	svc := GetBookingService()
	enter, leave := serviceTestSlot(0, 8, 17)

	_, bErr := svc.CreateBooking(user, &BookingInput{Enter: enter, Leave: leave})
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorInvalid)
	_, bErr = svc.CreateBooking(user, &BookingInput{SpaceID: space.ID, Subject: CreateTestString(257), Enter: enter, Leave: leave})
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorInvalid)
	_, bErr = svc.CreateBooking(nil, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave})
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorForbidden)

	org2 := CreateTestOrg("other.com")
	foreignUser := CreateTestUserInOrg(org2)
	_, bErr = svc.CreateBooking(foreignUser, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave})
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorForbidden)
}

func TestBookingServicePrepareCommitForOtherUser(t *testing.T) {
	org, _, _, space := setupServiceTest(t)
	admin := CreateTestUserOrgAdmin(org)
	other := CreateTestUserInOrg(org)
	svc := GetBookingService()
	enter, leave := serviceTestSlot(0, 8, 17)

	p, bErr := svc.PrepareCreate(admin, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave})
	if bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	CheckTestString(t, admin.ID, p.Booking.UserID)
	p.Booking.UserID = other.ID
	if bErr := svc.CommitCreate(admin, p); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	stored, err := GetBookingRepository().GetOne(p.Booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	CheckTestString(t, other.ID, stored.UserID)
}

func TestBookingServiceDisabledSpaceOnlyForSpaceAdmins(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	space.Enabled = false
	GetSpaceRepository().Update(space)
	svc := GetBookingService()
	enter, leave := serviceTestSlot(0, 8, 17)

	_, bErr := svc.CreateBooking(user, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave})
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorInvalid)
	admin := CreateTestUserOrgAdmin(org)
	_, bErr = svc.CreateBooking(admin, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave})
	CheckTestBool(t, true, bErr == nil)
}

func TestBookingServiceCheckBooking(t *testing.T) {
	org, user, location, space := setupServiceTest(t)
	svc := GetBookingService()
	enter, leave := serviceTestSlot(0, 8, 17)
	location, _ = GetLocationRepository().GetOne(location.ID)

	bErr := svc.CheckBooking(&BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave}, location, user, "", 0)
	CheckTestBool(t, true, bErr == nil)

	bErr = svc.CheckBooking(&BookingInput{SpaceID: space.ID, Enter: time.Now().AddDate(0, 0, -3), Leave: time.Now().AddDate(0, 0, -3).Add(time.Hour)}, location, user, "", 0)
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorInvalid)
	CheckTestInt(t, BookingCodeInPast, bErr.Code)

	GetSettingsRepository().Set(org.ID, SettingMaxBookingsPerUser.Name, "1")
	bErr = svc.CheckBooking(&BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave}, location, user, "", 1)
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorInvalid)
	CheckTestInt(t, BookingCodeTooManyUpcomingBookings, bErr.Code)

	location.BookableDays = "2,3"
	bErr = svc.CheckBooking(&BookingInput{Enter: enter, Leave: leave}, location, user, "", 0)
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorInvalid)
	CheckTestInt(t, BookingCodeInvalidWeekday, bErr.Code)
}

func TestBookingServiceCheckBookingSpaceLookupFails(t *testing.T) {
	_, user, location, space := setupServiceTest(t)
	svc := GetBookingService()
	enter, leave := serviceTestSlot(0, 8, 17)
	location, _ = GetLocationRepository().GetOne(location.ID)
	GetSpaceRepository().Delete(space)

	bErr := svc.CheckBooking(&BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave}, location, user, "", 0)
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorInternal)
}

func TestBookingServiceForeignSpaceRevealsNothing(t *testing.T) {
	_, _, _, space := setupServiceTest(t)
	space.RequireSubject = true
	GetSpaceRepository().Update(space)
	org2 := CreateTestOrg("other.com")
	foreignUser := CreateTestUserInOrg(org2)
	enter, leave := serviceTestSlot(0, 8, 17)

	// Without a subject, a same-organization user would get
	// BookingCodeSubjectRequired; a foreign user only learns "forbidden".
	_, bErr := GetBookingService().CreateBooking(foreignUser, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave})
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorForbidden)
	CheckTestInt(t, 0, bErr.Code)
}

func TestBookingServiceDeleteBooking(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	svc := GetBookingService()
	deleted := make(chan string, 1)
	svc.SetOnDeleted(func(e *Booking) { deleted <- e.ID })
	defer svc.SetOnDeleted(nil)

	enter, leave := serviceTestSlot(0, 8, 17)
	e, bErr := svc.CreateBooking(user, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave})
	if bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}

	// Other users of the organization and users of other organizations may
	// not delete it.
	otherUser := CreateTestUserInOrg(org)
	bErr = svc.DeleteBooking(otherUser, e.ID)
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorForbidden)
	foreignUser := CreateTestUserInOrg(CreateTestOrg("other.com"))
	bErr = svc.DeleteBooking(foreignUser, e.ID)
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorForbidden)

	if bErr := svc.DeleteBooking(user, e.ID); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	select {
	case id := <-deleted:
		CheckTestString(t, e.ID, id)
	case <-time.After(5 * time.Second):
		t.Fatal("OnDeleted was not called")
	}
	bErr = svc.DeleteBooking(user, e.ID)
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorNotFound)
}

func TestBookingServiceDeleteBookingRules(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	svc := GetBookingService()
	GetSettingsRepository().Set(org.ID, SettingEnableMaxHourBeforeDelete.Name, "1")
	GetSettingsRepository().Set(org.ID, SettingMaxHoursBeforeDelete.Name, "24")

	// Starting too soon.
	soon := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: time.Now().UTC().Add(2 * time.Hour), Leave: time.Now().UTC().Add(3 * time.Hour)}
	GetBookingRepository().Create(soon)
	bErr := svc.DeleteBooking(user, soon.ID)
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorForbidden)
	CheckTestInt(t, BookingCodeMaxHoursBeforeDelete, bErr.Code)

	// Already ended.
	past := &Booking{UserID: user.ID, SpaceID: space.ID, Enter: time.Now().UTC().Add(-72 * time.Hour), Leave: time.Now().UTC().Add(-71 * time.Hour)}
	GetBookingRepository().Create(past)
	bErr = svc.DeleteBooking(user, past.ID)
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorInvalid)

	// Bookings admins may delete other users' bookings, ignoring the time
	// limit only with "no admin restrictions".
	admin := CreateTestUserOrgAdmin(org)
	bErr = svc.DeleteBooking(admin, soon.ID)
	CheckTestBool(t, true, bErr != nil && bErr.Code == BookingCodeMaxHoursBeforeDelete)
	GetSettingsRepository().Set(org.ID, SettingNoAdminRestrictions.Name, "1")
	if bErr := svc.DeleteBooking(admin, soon.ID); bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
}

func TestBookingServicePendingApprovalsRequireWritePermission(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	approver := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelWrite,
	})
	group := CreateTestGroup(org, user)
	GetGroupRepository().AddMembers(group, []string{approver.ID})
	GetSpaceRepository().AddApprovers(space, []string{group.ID})
	CreateTestBooking9To5(CreateTestUserInOrg(org), space, 1)
	svc := GetBookingService()

	list, bErr := svc.GetPendingApprovals(user)
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorForbidden)
	CheckTestInt(t, 0, len(list))
	count, bErr := svc.GetPendingApprovalsCount(user)
	CheckTestBool(t, true, bErr != nil && bErr.Kind == BookingErrorForbidden)
	CheckTestInt(t, 0, count)

	list, bErr = svc.GetPendingApprovals(approver)
	CheckTestIsNil(t, bErr)
	CheckTestInt(t, 1, len(list))
	count, bErr = svc.GetPendingApprovalsCount(approver)
	CheckTestIsNil(t, bErr)
	CheckTestInt(t, 1, count)
}

func TestBookingServicePublicBookingDuration(t *testing.T) {
	org, _, _, _ := setupServiceTest(t)
	svc := GetBookingService()

	enter, leave := serviceTestSlot(0, 8, 20)
	CheckTestBool(t, true, svc.IsValidPublicBookingDuration(enter, leave, org.ID))

	GetSettingsRepository().Set(org.ID, SettingPublicBookingMinDurationHours.Name, "2")
	GetSettingsRepository().Set(org.ID, SettingPublicBookingMaxDurationHours.Name, "4")
	enter, leave = serviceTestSlot(0, 8, 9)
	CheckTestBool(t, false, svc.IsValidPublicBookingDuration(enter, leave, org.ID))
	enter, leave = serviceTestSlot(0, 8, 10)
	CheckTestBool(t, true, svc.IsValidPublicBookingDuration(enter, leave, org.ID))
	enter, leave = serviceTestSlot(0, 8, 12)
	CheckTestBool(t, true, svc.IsValidPublicBookingDuration(enter, leave, org.ID))
	CheckTestBool(t, true, svc.IsValidPublicBookingDuration(enter, leave.Add(-time.Second), org.ID))
	enter, leave = serviceTestSlot(0, 8, 13)
	CheckTestBool(t, false, svc.IsValidPublicBookingDuration(enter, leave, org.ID))

	GetSettingsRepository().Set(org.ID, SettingPublicBookingMinDurationHours.Name, "0")
	enter, leave = serviceTestSlot(0, 8, 9)
	CheckTestBool(t, true, svc.IsValidPublicBookingDuration(enter, leave, org.ID))
}

func TestBookingServicePublicBookingDurationLimitsIncludeOrgLimits(t *testing.T) {
	org, _, _, _ := setupServiceTest(t)
	svc := GetBookingService()
	GetSettingsRepository().Set(org.ID, SettingMinBookingDurationHours.Name, "0")
	GetSettingsRepository().Set(org.ID, SettingMaxBookingDurationHours.Name, "12")

	minHours, maxHours := svc.GetPublicBookingDurationLimits(org.ID)
	CheckTestInt(t, 0, minHours)
	CheckTestInt(t, 12, maxHours)

	GetSettingsRepository().Set(org.ID, SettingPublicBookingMinDurationHours.Name, "2")
	GetSettingsRepository().Set(org.ID, SettingPublicBookingMaxDurationHours.Name, "16")
	minHours, maxHours = svc.GetPublicBookingDurationLimits(org.ID)
	CheckTestInt(t, 2, minHours)
	CheckTestInt(t, 12, maxHours)

	GetSettingsRepository().Set(org.ID, SettingMinBookingDurationHours.Name, "3")
	GetSettingsRepository().Set(org.ID, SettingPublicBookingMaxDurationHours.Name, "6")
	minHours, maxHours = svc.GetPublicBookingDurationLimits(org.ID)
	CheckTestInt(t, 3, minHours)
	CheckTestInt(t, 6, maxHours)

	enter, leave := serviceTestSlot(0, 8, 10)
	CheckTestBool(t, false, svc.IsValidPublicBookingDuration(enter, leave, org.ID))
	enter, leave = serviceTestSlot(0, 8, 11)
	CheckTestBool(t, true, svc.IsValidPublicBookingDuration(enter, leave, org.ID))
}

func TestBookingServicePublicBookingDurationSettings(t *testing.T) {
	svc := GetBookingService()

	// no public limits
	CheckTestBool(t, true, svc.IsValidPublicBookingDurationSettings(0, 0, 0, 12, false))
	CheckTestBool(t, true, svc.IsValidPublicBookingDurationSettings(0, 0, 20, 12, false))
	// public limits only
	CheckTestBool(t, true, svc.IsValidPublicBookingDurationSettings(4, 4, 0, 12, false))
	CheckTestBool(t, false, svc.IsValidPublicBookingDurationSettings(10, 2, 0, 12, false))
	// public min exceeds org max
	CheckTestBool(t, false, svc.IsValidPublicBookingDurationSettings(14, 0, 0, 12, false))
	// org min exceeds public max
	CheckTestBool(t, false, svc.IsValidPublicBookingDurationSettings(0, 6, 8, 12, false))
	CheckTestBool(t, true, svc.IsValidPublicBookingDurationSettings(0, 0, 8, 12, false))
	// daily basis rounds org max up to full days
	CheckTestBool(t, false, svc.IsValidPublicBookingDurationSettings(16, 0, 20, 12, false))
	CheckTestBool(t, true, svc.IsValidPublicBookingDurationSettings(16, 0, 20, 12, true))
}

func TestBookingServiceGetFiltered(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	admin := CreateTestUserOrgAdmin(org)
	user2 := CreateTestUserInOrg(org)
	foreignUser := CreateTestUserInOrg(CreateTestOrg("test2.com"))
	CreateTestBooking9To5(user, space, 1)
	CreateTestBooking9To5(user2, space, 2)
	CreateTestBooking9To5(admin, space, 3)
	start := time.Now()
	end := start.Add(7 * 24 * time.Hour)
	s := GetBookingService()

	list, bErr := s.GetFiltered(admin, start, end, &BookingFilter{UserEmails: []string{user.Email, strings.ToUpper(user2.Email), user.Email, ""}})
	if bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	CheckTestInt(t, 2, len(list))

	_, bErr = s.GetFiltered(admin, start, end, &BookingFilter{UserEmails: []string{user.Email, foreignUser.Email}})
	if bErr == nil || bErr.Kind != BookingErrorInvalid {
		t.Fatalf("expected invalid, got %v", bErr)
	}

	_, bErr = s.GetFiltered(admin, start, end, &BookingFilter{LocationID: "invalid"})
	if bErr == nil || bErr.Kind != BookingErrorInvalid {
		t.Fatalf("expected invalid, got %v", bErr)
	}

	_, bErr = s.GetCurrent(user, &BookingFilter{})
	if bErr == nil || bErr.Kind != BookingErrorForbidden {
		t.Fatalf("expected forbidden, got %v", bErr)
	}
}

func TestBookingServiceMinHoursExactBoundary(t *testing.T) {
	org, user, _, _ := setupServiceTest(t)
	svc := GetBookingService()
	GetSettingsRepository().Set(org.ID, SettingMinBookingDurationHours.Name, "2")

	enter, leave := serviceTestSlot(0, 9, 11)
	CheckTestBool(t, true, svc.IsValidMinHoursBooking(enter, leave, org.ID, user))
	CheckTestBool(t, false, svc.IsValidMinHoursBooking(enter, leave.Add(-time.Second), org.ID, user))
}

func TestBookingServiceApprovedAfterUpdate(t *testing.T) {
	org, user, location, space := setupServiceTest(t)
	GetSettingsRepository().Set(org.ID, SettingFeatureGroups.Name, "1")
	approvalSpace := &Space{Name: "Approval", LocationID: location.ID, Enabled: true}
	GetSpaceRepository().Create(approvalSpace)
	group := CreateTestGroup(org, user)
	GetSpaceRepository().AddApprovers(approvalSpace, []string{group.ID})
	enter, leave := serviceTestSlot(0, 8, 17)
	enter2, leave2 := serviceTestSlot(1, 8, 17)
	svc := GetBookingService()

	approved := &Booking{SpaceID: space.ID, Enter: enter, Leave: leave, Approved: true}
	CheckTestBool(t, true, svc.ApprovedAfterUpdate(org.ID, approved, space, enter2, leave2))
	CheckTestBool(t, false, svc.ApprovedAfterUpdate(org.ID, approved, approvalSpace, enter, leave))

	approvedInApproval := &Booking{SpaceID: approvalSpace.ID, Enter: enter, Leave: leave, Approved: true}
	CheckTestBool(t, true, svc.ApprovedAfterUpdate(org.ID, approvedInApproval, approvalSpace, enter, leave))
	CheckTestBool(t, false, svc.ApprovedAfterUpdate(org.ID, approvedInApproval, approvalSpace, enter2, leave2))

	pending := &Booking{SpaceID: approvalSpace.ID, Enter: enter, Leave: leave, Approved: false}
	CheckTestBool(t, false, svc.ApprovedAfterUpdate(org.ID, pending, approvalSpace, enter, leave))
	CheckTestBool(t, true, svc.ApprovedAfterUpdate(org.ID, pending, space, enter, leave))
}

func TestBookingServiceLifecycleEffectsRunInOrder(t *testing.T) {
	_, user, _, space := setupServiceTest(t)
	release := make(chan struct{})
	events := make(chan string, 2)
	svc := GetBookingService()
	svc.SetOnCreated(func(e *Booking) {
		<-release
		events <- "created"
	})
	defer svc.SetOnCreated(nil)

	enter, leave := serviceTestSlot(0, 8, 17)
	e, bErr := svc.CreateBooking(user, &BookingInput{SpaceID: space.ID, Enter: enter, Leave: leave})
	if bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	svc.EnqueueLifecycleEffect(e.ID, func() { events <- "later" })

	select {
	case v := <-events:
		t.Fatalf("expected later effect to wait for created hook, got %s", v)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	CheckTestString(t, "created", <-events)
	CheckTestString(t, "later", <-events)
}

func TestBookingServiceGetPastBookingsForUser(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	user2 := CreateTestUserInOrg(org)
	foreignOrg := CreateTestOrg("test2.com")
	foreignUser := CreateTestUserInOrg(foreignOrg)
	_, foreignSpace := CreateTestLocationAndSpace(foreignOrg)
	older := CreateTestBooking9To5(user, space, -10)
	newer := CreateTestBooking9To5(user, space, -2)
	CreateTestBooking9To5(user, space, 3)
	CreateTestBooking9To5(user2, space, -2)
	CreateTestBooking9To5(foreignUser, foreignSpace, -2)
	end := time.Now().Add(7 * 24 * time.Hour)
	start := end.Add(-30 * 24 * time.Hour)
	s := GetBookingService()

	list, bErr := s.GetPastBookingsForUser(user, start, end)
	if bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	CheckTestInt(t, 2, len(list))
	CheckTestString(t, newer.ID, list[0].ID)
	CheckTestString(t, older.ID, list[1].ID)

	list, bErr = s.GetPastBookingsForUser(user, start, time.Now().Add(-5*24*time.Hour))
	if bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	CheckTestInt(t, 1, len(list))
	CheckTestString(t, older.ID, list[0].ID)

	list, bErr = s.GetPastBookingsForUser(foreignUser, start, end)
	if bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	CheckTestInt(t, 1, len(list))
}

func TestBookingRepositoryGetAllByUserInRangeScopedToOrganization(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	foreignOrg := CreateTestOrg("test2.com")
	CreateTestBooking9To5(user, space, -2)
	end := time.Now().Add(7 * 24 * time.Hour)
	start := end.Add(-30 * 24 * time.Hour)

	list, err := GetBookingRepository().GetAllByUserInRange(org.ID, user.ID, start, end)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	CheckTestInt(t, 1, len(list))

	list, err = GetBookingRepository().GetAllByUserInRange(foreignOrg.ID, user.ID, start, end)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	CheckTestInt(t, 0, len(list))
}

func TestBookingServiceGetPastBookingsForUserInvalidRange(t *testing.T) {
	_, user, _, _ := setupServiceTest(t)
	s := GetBookingService()
	now := time.Now()

	_, bErr := s.GetPastBookingsForUser(user, now, now.Add(-time.Hour))
	if bErr == nil || bErr.Kind != BookingErrorInvalid {
		t.Fatalf("expected invalid, got %v", bErr)
	}
	_, bErr = s.GetPastBookingsForUser(user, now, now)
	if bErr == nil || bErr.Kind != BookingErrorInvalid {
		t.Fatalf("expected invalid, got %v", bErr)
	}
	_, bErr = s.GetPastBookingsForUser(user, now.Add(-MaxPastBookingsRange-time.Hour), now)
	if bErr == nil || bErr.Kind != BookingErrorInvalid {
		t.Fatalf("expected invalid, got %v", bErr)
	}
}

func TestBookingServiceGetPastBookingsPageForUser(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	user2 := CreateTestUserInOrg(org)
	foreignOrg := CreateTestOrg("test2.com")
	foreignUser := CreateTestUserInOrg(foreignOrg)
	_, foreignSpace := CreateTestLocationAndSpace(foreignOrg)
	b1 := CreateTestBooking9To5(user, space, -1)
	b2 := CreateTestBooking9To5(user, space, -2)
	b3 := CreateTestBooking9To5(user, space, -3)
	CreateTestBooking9To5(user, space, 2)
	CreateTestBooking9To5(user2, space, -4)
	CreateTestBooking9To5(foreignUser, foreignSpace, -4)
	s := GetBookingService()

	list, bErr := s.GetPastBookingsPageForUser(user, 0, 2)
	if bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	CheckTestInt(t, 2, len(list))
	CheckTestString(t, b1.ID, list[0].ID)
	CheckTestString(t, b2.ID, list[1].ID)

	list, bErr = s.GetPastBookingsPageForUser(user, 2, 2)
	if bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	CheckTestInt(t, 1, len(list))
	CheckTestString(t, b3.ID, list[0].ID)

	list, bErr = s.GetPastBookingsPageForUser(user, 3, 2)
	if bErr != nil {
		t.Fatalf("unexpected error %v", bErr)
	}
	CheckTestInt(t, 0, len(list))
}

func TestBookingServiceGetPastBookingsPageForUserInvalid(t *testing.T) {
	_, user, _, _ := setupServiceTest(t)
	s := GetBookingService()
	for _, c := range [][2]int{{-1, 10}, {0, 0}, {0, MaxPastBookingsPageSize + 1}} {
		_, bErr := s.GetPastBookingsPageForUser(user, c[0], c[1])
		if bErr == nil || bErr.Kind != BookingErrorInvalid {
			t.Fatalf("offset %d limit %d: expected invalid, got %v", c[0], c[1], bErr)
		}
	}
}

func TestBookingServiceCanApproveBookingsInSpace(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	approver := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelWrite,
	})
	admin := CreateTestUserWithPermissions(org, map[Permission]PermissionLevel{
		PermissionApprovals: PermissionLevelAdmin,
	})
	svc := GetBookingService()

	// No approver groups: admin level only
	CheckTestBool(t, false, svc.CanApproveBookingsInSpace(approver, org.ID, space.ID))
	CheckTestBool(t, true, svc.CanApproveBookingsInSpace(admin, org.ID, space.ID))

	// Approver group without the user
	GetSpaceRepository().AddApprovers(space, []string{CreateTestGroup(org, user).ID})
	CheckTestBool(t, false, svc.CanApproveBookingsInSpace(approver, org.ID, space.ID))
	CheckTestBool(t, true, svc.CanApproveBookingsInSpace(admin, org.ID, space.ID))

	// Approver group including the user
	GetSpaceRepository().AddApprovers(space, []string{CreateTestGroup(org, approver).ID})
	CheckTestBool(t, true, svc.CanApproveBookingsInSpace(approver, org.ID, space.ID))

	// Group membership does not replace the permission
	CheckTestBool(t, false, svc.CanApproveBookingsInSpace(user, org.ID, space.ID))
}

func TestBookingServiceApprovalNotificationRecipients(t *testing.T) {
	org, user, _, space := setupServiceTest(t)
	otherOrg := CreateTestOrg("other.com")
	enable := func(u *User) *User {
		t.Helper()
		if err := GetUserPreferencesRepository().Set(u.ID, PreferenceApprovalNotifications.Name, "1"); err != nil {
			t.Fatal(err)
		}
		return u
	}
	withLevel := func(o *Organization, level PermissionLevel) *User {
		return CreateTestUserWithPermissions(o, map[Permission]PermissionLevel{PermissionApprovals: level})
	}
	check := func(expected ...*User) {
		t.Helper()
		recipients, err := GetBookingService().GetApprovalNotificationRecipients(org.ID, space.ID)
		if err != nil {
			t.Fatal(err)
		}
		CheckTestInt(t, len(expected), len(recipients))
		for _, u := range expected {
			CheckTestBool(t, true, slices.ContainsFunc(recipients, func(r *User) bool { return r.ID == u.ID }))
		}
	}

	approvalAdmin := enable(withLevel(org, PermissionLevelAdmin))
	orgAdmin := enable(CreateTestUserOrgAdmin(org))
	writer := enable(withLevel(org, PermissionLevelWrite))
	enable(user)
	enable(withLevel(otherOrg, PermissionLevelAdmin))
	withLevel(org, PermissionLevelAdmin) // notifications not enabled
	disabled := enable(withLevel(org, PermissionLevelAdmin))
	if err := GetUserRepository().SetDisabled(disabled, true); err != nil {
		t.Fatal(err)
	}

	lock := func(u *User) *User {
		t.Helper()
		banExpiry := time.Now().Add(time.Hour)
		u.Disabled = true
		u.BanExpiry = &banExpiry
		if err := GetUserRepository().Update(u); err != nil {
			t.Fatal(err)
		}
		return u
	}
	lockedAdmin := lock(enable(withLevel(org, PermissionLevelAdmin)))
	lockedMember := lock(enable(CreateTestUserInOrg(org)))
	disabledMember := enable(CreateTestUserInOrg(org))
	if err := GetUserRepository().SetDisabled(disabledMember, true); err != nil {
		t.Fatal(err)
	}

	check(approvalAdmin, orgAdmin, lockedAdmin)

	group := CreateTestGroup(org, writer)
	if err := GetGroupRepository().AddMembers(group, []string{approvalAdmin.ID, disabled.ID, disabledMember.ID, lockedMember.ID}); err != nil {
		t.Fatal(err)
	}
	if err := GetSpaceRepository().AddApprovers(space, []string{group.ID}); err != nil {
		t.Fatal(err)
	}
	check(approvalAdmin, orgAdmin, lockedAdmin, writer, lockedMember)
}
