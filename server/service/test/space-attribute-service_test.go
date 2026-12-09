package test

import (
	"database/sql"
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

// Legacy data may already contain duplicate labels (e.g. created before the
// uniqueness check, or produced by the trimming migration). Updating one of
// them must still detect the other duplicate instead of matching itself.
func TestSpaceAttributeServiceUpdateWithLegacyDuplicates(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	admin := CreateTestUserOrgAdmin(org)
	s := GetSpaceAttributeService()
	repo := GetSpaceAttributeRepository()

	a := &SpaceAttribute{OrganizationID: org.ID, Label: "Monitor", Type: SettingTypeString, SpaceApplicable: true}
	if err := repo.Create(a); err != nil {
		t.Fatal(err)
	}
	b := &SpaceAttribute{OrganizationID: org.ID, Label: "Monitor", Type: SettingTypeString, SpaceApplicable: true}
	if err := repo.Create(b); err != nil {
		t.Fatal(err)
	}

	// Negative: both rows share the label, so keeping it conflicts with the other row
	err := s.Update(admin, a.ID, &SpaceAttributeInput{Label: "Monitor", Type: SettingTypeString})
	CheckTestBool(t, true, err == ErrSpaceAttributeLabelAlreadyExists)
	err = s.Update(admin, b.ID, &SpaceAttributeInput{Label: "monitor", Type: SettingTypeString})
	CheckTestBool(t, true, err == ErrSpaceAttributeLabelAlreadyExists)

	// Positive: renaming to a unique label succeeds
	err = s.Update(admin, a.ID, &SpaceAttributeInput{Label: "Monitor 2", Type: SettingTypeString})
	CheckTestIsNil(t, err)

	// Positive: the remaining row is no longer a duplicate and can be saved unchanged
	err = s.Update(admin, b.ID, &SpaceAttributeInput{Label: "Monitor", Type: SettingTypeString})
	CheckTestIsNil(t, err)
}

func TestSpaceAttributeRepositoryGetByLabelExcludesID(t *testing.T) {
	ClearTestDB()
	org := CreateTestOrg("test.com")
	repo := GetSpaceAttributeRepository()
	a := &SpaceAttribute{OrganizationID: org.ID, Label: "Monitor", Type: SettingTypeString}
	if err := repo.Create(a); err != nil {
		t.Fatal(err)
	}

	found, err := repo.GetByLabel(org.ID, "MONITOR", "")
	CheckTestIsNil(t, err)
	CheckTestString(t, a.ID, found.ID)

	_, err = repo.GetByLabel(org.ID, "monitor", a.ID)
	CheckTestBool(t, true, err == sql.ErrNoRows)

	_, err = repo.GetByLabel(org.ID, "other", "")
	CheckTestBool(t, true, err == sql.ErrNoRows)
}
