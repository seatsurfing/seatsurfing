package service

import (
	"database/sql"
	"errors"
	"strings"
	"sync"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

type SpaceAttributeService struct{}

var spaceAttributeService *SpaceAttributeService
var spaceAttributeServiceOnce sync.Once

func GetSpaceAttributeService() *SpaceAttributeService {
	spaceAttributeServiceOnce.Do(func() {
		spaceAttributeService = &SpaceAttributeService{}
	})
	return spaceAttributeService
}

const SpaceAttributeCodeLabelAlreadyExists = 8003

var (
	ErrSpaceAttributeForbidden          = errors.New("not allowed to manage space attributes")
	ErrSpaceAttributeNotFound           = errors.New("space attribute not found")
	ErrSpaceAttributeInvalid            = errors.New("space attribute label must not be empty")
	ErrSpaceAttributeLabelAlreadyExists = errors.New("space attribute label already exists")
)

type SpaceAttributeInput struct {
	Label              string
	Type               SettingType
	SpaceApplicable    bool
	LocationApplicable bool
}

func (s *SpaceAttributeService) checkLabelAvailable(organizationID, label, ownID string) error {
	if label == "" {
		return ErrSpaceAttributeInvalid
	}
	existing, err := GetSpaceAttributeRepository().GetByLabel(organizationID, label)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if existing.ID != ownID {
		return ErrSpaceAttributeLabelAlreadyExists
	}
	return nil
}

func (s *SpaceAttributeService) Create(user *User, in *SpaceAttributeInput) (*SpaceAttribute, error) {
	if !HasPermission(user, user.OrganizationID, PermissionSpaceAttributes, PermissionLevelAdmin) {
		return nil, ErrSpaceAttributeForbidden
	}
	label := strings.TrimSpace(in.Label)
	if err := s.checkLabelAvailable(user.OrganizationID, label, ""); err != nil {
		return nil, err
	}
	e := &SpaceAttribute{
		OrganizationID:     user.OrganizationID,
		Label:              label,
		Type:               in.Type,
		SpaceApplicable:    in.SpaceApplicable,
		LocationApplicable: in.LocationApplicable,
	}
	if err := GetSpaceAttributeRepository().Create(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *SpaceAttributeService) Update(user *User, id string, in *SpaceAttributeInput) error {
	if !ValidateGUID(id) {
		return ErrSpaceAttributeNotFound
	}
	e, err := GetSpaceAttributeRepository().GetOne(id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrSpaceAttributeNotFound
	}
	if err != nil {
		return err
	}
	if !HasPermission(user, e.OrganizationID, PermissionSpaceAttributes, PermissionLevelAdmin) {
		return ErrSpaceAttributeForbidden
	}
	label := strings.TrimSpace(in.Label)
	if err := s.checkLabelAvailable(e.OrganizationID, label, e.ID); err != nil {
		return err
	}
	e.Label = label
	e.Type = in.Type
	e.SpaceApplicable = in.SpaceApplicable
	e.LocationApplicable = in.LocationApplicable
	return GetSpaceAttributeRepository().Update(e)
}
