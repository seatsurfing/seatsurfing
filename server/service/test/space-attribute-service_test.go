package test

import (
	"testing"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestSpaceAttributeServiceDuplicateLabel(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	s := GetSpaceAttributeService()

	a, err := s.Create(admin, &SpaceAttributeInput{Label: "Monitor", Type: SettingTypeString, SpaceApplicable: true})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Create(admin, &SpaceAttributeInput{Label: "Whiteboard", Type: SettingTypeBool, SpaceApplicable: true})
	if err != nil {
		t.Fatal(err)
	}

	_, err = s.Create(admin, &SpaceAttributeInput{Label: " MONITOR ", Type: SettingTypeBool})
	CheckTestBool(t, true, err == ErrSpaceAttributeLabelAlreadyExists)

	err = s.Update(admin, b.ID, &SpaceAttributeInput{Label: "monitor", Type: SettingTypeBool})
	CheckTestBool(t, true, err == ErrSpaceAttributeLabelAlreadyExists)

	err = s.Update(admin, a.ID, &SpaceAttributeInput{Label: "monitor", Type: SettingTypeInt})
	CheckTestIsNil(t, err)
}

func TestSpaceAttributeServiceTrimsLabel(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	s := GetSpaceAttributeService()

	a, err := s.Create(admin, &SpaceAttributeInput{Label: "  Monitor\t", Type: SettingTypeString})
	if err != nil {
		t.Fatal(err)
	}
	e, _ := GetSpaceAttributeRepository().GetOne(a.ID)
	CheckTestString(t, "Monitor", e.Label)

	err = s.Update(admin, a.ID, &SpaceAttributeInput{Label: " Big Monitor ", Type: SettingTypeString})
	CheckTestIsNil(t, err)
	e, _ = GetSpaceAttributeRepository().GetOne(a.ID)
	CheckTestString(t, "Big Monitor", e.Label)

	err = s.Update(admin, a.ID, &SpaceAttributeInput{Label: " \t ", Type: SettingTypeString})
	CheckTestBool(t, true, err == ErrSpaceAttributeInvalid)
}

func TestSpaceAttributeServiceEmptyLabel(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)

	_, err := GetSpaceAttributeService().Create(admin, &SpaceAttributeInput{Label: "   ", Type: SettingTypeString})
	CheckTestBool(t, true, err == ErrSpaceAttributeInvalid)
}

func TestSpaceAttributeServiceForbidden(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	user := CreateTestUserInOrg(org)

	_, err := GetSpaceAttributeService().Create(user, &SpaceAttributeInput{Label: "Monitor", Type: SettingTypeString})
	CheckTestBool(t, true, err == ErrSpaceAttributeForbidden)
}
