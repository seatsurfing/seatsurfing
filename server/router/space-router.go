package router

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	"github.com/seatsurfing/seatsurfing/server/service"
)

type SpaceRouter struct {
}

type SpaceAttributeValueRequest struct {
	AttributeID string `json:"attributeId" validate:"required,uuid"`
	Value       string `json:"value" validate:"max=256"`
}

type CreateSpaceRequest struct {
	Name                  string                       `json:"name" validate:"required,max=128"`
	X                     uint                         `json:"x" validate:"max=100000"`
	Y                     uint                         `json:"y" validate:"max=100000"`
	Width                 uint                         `json:"width" validate:"max=5000"`
	Height                uint                         `json:"height" validate:"max=5000"`
	Rotation              uint                         `json:"rotation" validate:"max=359"`
	RequireSubject        bool                         `json:"requireSubject"`
	Enabled               bool                         `json:"enabled"`
	KioskEnabled          bool                         `json:"kioskEnabled"`
	Shape                 string                       `json:"shape" validate:"oneof=rect circle trapezoid"`
	FontSize              string                       `json:"fontSize" validate:"oneof=small normal big bigger"`
	Attributes            []SpaceAttributeValueRequest `json:"attributes" validate:"dive"`
	ApproverUserIDs       *[]string                    `json:"approverUserIds,omitempty" validate:"omitempty,dive,uuid"`
	ApproverGroupIDs      []string                     `json:"approverGroupIds" validate:"dive,uuid"`
	AllowedBookerGroupIDs []string                     `json:"allowedBookerGroupIds" validate:"dive,uuid"`
	PublicBookingEnabled  bool                         `json:"publicBookingEnabled"`
	BlockedFrom           string                       `json:"blockedFrom"`
	BlockedUntil          string                       `json:"blockedUntil"`
}

type UpdateSpaceRequest struct {
	CreateSpaceRequest
	ID string `json:"id"`
}

type SpaceBulkUpdateRequest struct {
	Creates   []CreateSpaceRequest `json:"creates" validate:"max=64,dive"`
	Updates   []UpdateSpaceRequest `json:"updates" validate:"max=64,dive"`
	DeleteIDs []string             `json:"deleteIds" validate:"max=64"`
}

type BulkUpdateItemResponse struct {
	ID      string `json:"id"`
	Success bool   `json:"success"`
}

type BulkUpdateResponse struct {
	Creates []BulkUpdateItemResponse `json:"creates"`
	Updates []BulkUpdateItemResponse `json:"updates"`
	Deletes []BulkUpdateItemResponse `json:"deletes"`
}

type GetSpaceResponse struct {
	ApproverUsers []*GetUserSearchResponse `json:"approverUsers,omitempty"`
	ID            string                   `json:"id"`
	Available     bool                     `json:"available"`
	LocationID    string                   `json:"locationId"`
	Location      *GetLocationResponse     `json:"location,omitempty"`
	HasImage      bool                     `json:"hasImage"`
	CreateSpaceRequest
}

type GetSpaceImageResponse struct {
	Width    uint   `json:"width"`
	Height   uint   `json:"height"`
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type GetSpaceAvailabilityBookingsResponse struct {
	BookingID     string    `json:"id"`
	RecurringID   string    `json:"recurringId"`
	UserID        string    `json:"userId"`
	UserEmail     string    `json:"userEmail"`
	UserFirstname string    `json:"userFirstname"`
	UserLastname  string    `json:"userLastname"`
	Enter         time.Time `json:"enter"`
	Leave         time.Time `json:"leave"`
	Subject       string    `json:"subject"`
	Approved      bool      `json:"approved"`
}

type GetSpaceAvailabilityResponse struct {
	GetSpaceResponse
	Bookings           []*GetSpaceAvailabilityBookingsResponse `json:"bookings"`
	IsAllowed          bool                                    `json:"allowed"`
	IsApprovalRequired bool                                    `json:"approvalRequired"`
}

type GetSpaceAvailabilityRequest struct {
	Enter      time.Time         `json:"enter"`
	Leave      time.Time         `json:"leave"`
	SpaceID    string            `json:"spaceId"`
	Attributes []SearchAttribute `json:"attributes" validate:"dive"`
}

func (router *SpaceRouter) SetupRoutes(s *mux.Router) {

	// Availability
	s.HandleFunc("/availability", router.getAvailability).Methods("GET")
	s.HandleFunc("/{id}/availability", router.getSingleSpaceAvailability).Methods("GET")

	s.HandleFunc("/bulk", router.bulkUpdate).Methods("POST")
	s.HandleFunc("/{id}/approver/remove", router.removeApprovers).Methods("POST")
	s.HandleFunc("/{id}/approver", router.getApprovers).Methods("GET")
	s.HandleFunc("/{id}/approver", router.addApprovers).Methods("PUT")
	s.HandleFunc("/{id}/allowedbooker/remove", router.removeAllowedBookers).Methods("POST")
	s.HandleFunc("/{id}/allowedbooker", router.getAllowedBookers).Methods("GET")
	s.HandleFunc("/{id}/allowedbooker", router.addAllowedBookers).Methods("PUT")
	s.HandleFunc("/{id}/image", router.getImage).Methods("GET")
	s.HandleFunc("/{id}/image", router.setImage).Methods("POST")
	s.HandleFunc("/{id}/image", router.deleteImage).Methods("DELETE")
	s.HandleFunc("/{id}", router.getOne).Methods("GET")
	s.HandleFunc("/{id}", router.update).Methods("PUT")
	s.HandleFunc("/{id}", router.delete).Methods("DELETE")
	s.HandleFunc("/", router.create).Methods("POST")
	s.HandleFunc("/", router.getAll).Methods("GET")
}

func (router *SpaceRouter) getOne(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	e, err := GetSpaceRepository().GetOne(vars["id"])
	if err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	location, err := GetLocationRepository().GetOne(e.LocationID)
	if err != nil {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !CanAccessOrg(user, location.OrganizationID) {
		SendForbidden(w)
		return
	}
	if !CheckLocationVisible(w, r, user, location) {
		return
	}
	attributes, err := GetSpaceAttributeValueRepository().GetAllForEntity(e.ID, SpaceAttributeValueEntityTypeSpace)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	approvers, err := GetSpaceRepository().GetAllApproversForSpaceList([]string{e.ID})
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	allowedBookers, err := GetSpaceRepository().GetAllAllowedBookersForSpaceList([]string{e.ID})
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	spacesWithImage, err := GetSpaceImageRepository().GetSpaceIDsWithImage([]string{e.ID}, location.OrganizationID)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	res := router.copyToRestModel(e, attributes, approvers, allowedBookers)
	if err := router.appendUserApprovers(user, location.OrganizationID, []string{e.ID}, []*GetSpaceResponse{res}); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	res.HasImage = spacesWithImage[e.ID]
	SendJSON(w, res)
}

func (router *SpaceRouter) getSingleSpaceAvailability(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	router._getAvailability(vars["id"], w, r)
}

func (router *SpaceRouter) getAvailability(w http.ResponseWriter, r *http.Request) {
	router._getAvailability("", w, r)
}

func (router *SpaceRouter) _getAvailability(spaceID string, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	locationId := vars["locationId"]
	location, err := GetLocationRepository().GetOne(locationId)
	if err != nil {
		SendBadRequest(w)
		return
	}
	var enter, leave time.Time
	hasExplicitRange := r.URL.Query().Has("enter") && r.URL.Query().Has("leave")
	if !r.URL.Query().Has("enter") && !r.URL.Query().Has("leave") {
		tz := GetLocationRepository().GetTimezone(location)
		tzLocation, err := time.LoadLocation(tz)
		if err != nil || tzLocation == nil {
			log.Println("Error loading timezone:", tz, "Error:", err)
			SendInternalServerError(w)
			return
		}
		enter = time.Now().In(tzLocation).Add(time.Minute * -1)
		leave = time.Now().In(tzLocation).Add(time.Minute * +1)
	} else if hasExplicitRange {
		var err error
		if enter, err = time.Parse(time.RFC3339Nano, r.URL.Query().Get("enter")); err != nil {
			SendBadRequest(w)
			return
		}
		if leave, err = time.Parse(time.RFC3339Nano, r.URL.Query().Get("leave")); err != nil {
			SendBadRequest(w)
			return
		}
	} else {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !CanAccessOrg(user, location.OrganizationID) {
		SendForbidden(w)
		return
	}
	if !CheckLocationVisible(w, r, user, location) {
		return
	}
	if hasExplicitRange {
		// Bookings are stored and compared as wall-clock times of the
		// location's time zone (the zone offset is dropped at the database
		// boundary), so validate the range on the UTC wall clocks of the
		// parsed values, which are exactly the wall clocks the query will
		// compare against.
		enterWall := enter.UTC()
		leaveWall := leave.UTC()
		if !leaveWall.After(enterWall) {
			SendBadRequest(w)
			return
		}
		if leaveWall.Sub(enterWall) > maxSpaceAvailabilityRange(location) {
			SendBadRequest(w)
			return
		}
		if !HasPermission(user, location.OrganizationID, PermissionBookings, PermissionLevelRead) {
			// Users without read access to bookings only ever see the
			// current day onward. Older bookings remain available through
			// the presence report, which is permission-gated.
			tz := GetLocationRepository().GetTimezone(location)
			tzLocation, err := time.LoadLocation(tz)
			if err != nil || tzLocation == nil {
				log.Println("Error loading timezone:", tz, "Error:", err)
				SendInternalServerError(w)
				return
			}
			now := time.Now().In(tzLocation)
			startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
			if enterWall.Before(startOfToday) {
				enter = startOfToday
			}
		}
		var err error
		enter, err = GetLocationRepository().AttachTimezoneInformation(enter, location)
		if err != nil {
			SendInternalServerError(w)
			return
		}
		leave, err = GetLocationRepository().AttachTimezoneInformation(leave, location)
		if err != nil {
			SendInternalServerError(w)
			return
		}
	}
	attributes := []SearchAttribute{}
	if r.URL.Query().Has("attributes") {
		json.Unmarshal([]byte(r.URL.Query().Get("attributes")), &attributes)
	}
	list, err := service.GetSpaceService().GetAvailabilityForUser(user, location, spaceID, enter, leave, attributes)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	res := []*GetSpaceAvailabilityResponse{}
	for _, e := range list {
		m := &GetSpaceAvailabilityResponse{}
		m.ID = e.Space.ID
		m.LocationID = e.Space.LocationID
		m.Name = e.Space.Name
		m.X = e.Space.X
		m.Y = e.Space.Y
		m.Width = e.Space.Width
		m.Height = e.Space.Height
		m.Rotation = e.Space.Rotation
		m.RequireSubject = e.Space.RequireSubject
		m.Enabled = e.Space.Enabled
		m.Shape = e.Space.Shape
		m.FontSize = e.Space.FontSize
		m.BlockedFrom = formatDateOnly(e.Space.BlockedFrom)
		m.BlockedUntil = formatDateOnly(e.Space.BlockedUntil)
		m.Available = e.Available
		m.IsAllowed = e.Allowed
		m.IsApprovalRequired = e.ApprovalRequired
		m.HasImage = e.HasImage
		router.appendAttributesToRestModel(&m.GetSpaceResponse, e.Attributes)
		m.Bookings = []*GetSpaceAvailabilityBookingsResponse{}
		for _, booking := range e.Bookings {
			m.Bookings = append(m.Bookings, &GetSpaceAvailabilityBookingsResponse{
				BookingID:     booking.BookingID,
				RecurringID:   booking.RecurringID,
				UserID:        booking.UserID,
				UserEmail:     booking.UserEmail,
				UserFirstname: booking.UserFirstname,
				UserLastname:  booking.UserLastname,
				Enter:         booking.Enter,
				Leave:         booking.Leave,
				Subject:       booking.Subject,
				Approved:      booking.Approved,
			})
		}
		res = append(res, m)
	}
	SendJSON(w, res)
}

// maxSpaceAvailabilityRange bounds the time window a single availability
// request may span. The bound must cover the longest window the clients
// request: the booking page's month calendar (a month plus a week on either
// side, with slack for daylight saving transitions) and the organization's
// maximum booking duration, since multi-day booking slots and the admin
// booking editor query the booked slot itself. The slack on the booking
// duration covers the full-day rounding of daily-basis bookings and daylight
// saving corrections.
func maxSpaceAvailabilityRange(location *Location) time.Duration {
	maxRange := 48 * 24 * time.Hour
	if maxHours, err := GetSettingsRepository().GetInt(location.OrganizationID, SettingMaxBookingDurationHours.Name); err == nil && maxHours > 0 {
		if d := time.Duration(maxHours)*time.Hour + 48*time.Hour; d > maxRange {
			maxRange = d
		}
	}
	return maxRange
}

func (router *SpaceRouter) bulkUpdate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	location, err := GetLocationRepository().GetOne(vars["locationId"])
	if err != nil {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	var m SpaceBulkUpdateRequest
	if UnmarshalValidateBody(r, &m) != nil {
		SendBadRequest(w)
		return
	}
	if len(m.Creates)+len(m.Updates)+len(m.DeleteIDs) > 64 {
		SendBadRequest(w)
		return
	}
	availableAttributes, err := GetSpaceAttributeRepository().GetAll(location.OrganizationID)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}

	res := BulkUpdateResponse{
		Creates: []BulkUpdateItemResponse{},
		Updates: []BulkUpdateItemResponse{},
		Deletes: []BulkUpdateItemResponse{},
	}

	// Process deletes
	if m.DeleteIDs != nil {
		for _, deleteID := range m.DeleteIDs {
			e, err := GetSpaceRepository().GetOne(deleteID)
			if err != nil || e.LocationID != location.ID {
				res.Deletes = append(res.Deletes, BulkUpdateItemResponse{ID: deleteID, Success: false})
			} else {
				if err := GetSpaceRepository().Delete(e); err != nil {
					res.Deletes = append(res.Deletes, BulkUpdateItemResponse{ID: deleteID, Success: false})
				} else {
					res.Deletes = append(res.Deletes, BulkUpdateItemResponse{ID: deleteID, Success: true})
				}
			}
		}
	}

	// Process creates
	if m.Creates != nil {
		for _, mSpace := range m.Creates {
			if err := router.validateGroupReferences(user, &mSpace, location.OrganizationID); err != nil {
				res.Creates = append(res.Creates, BulkUpdateItemResponse{ID: "", Success: false})
				continue
			}
			e, ok := router.copyFromRestModel(&mSpace)
			if !ok {
				res.Creates = append(res.Creates, BulkUpdateItemResponse{ID: "", Success: false})
				continue
			}
			e.LocationID = vars["locationId"]
			if err := router.saveWithApprovers(user, e, &mSpace, location.OrganizationID, true); err != nil {
				log.Println(err)
				res.Creates = append(res.Creates, BulkUpdateItemResponse{ID: "", Success: false})
			} else {
				if err := router.applySpaceAttributes(availableAttributes, e, &mSpace); err != nil {
					log.Println("Could not apply space attributes:", err)
				}

				if err := router.applyAllowBookers(e, &mSpace); err != nil {
					log.Println("Could not apply allow bookers:", err)
				}
				res.Creates = append(res.Creates, BulkUpdateItemResponse{ID: e.ID, Success: true})
			}
		}
	}

	// Process updates
	if m.Updates != nil {
		for _, mSpace := range m.Updates {
			existing, err := GetSpaceRepository().GetOne(mSpace.ID)
			if err != nil || existing.LocationID != location.ID {
				res.Updates = append(res.Updates, BulkUpdateItemResponse{ID: "", Success: false})
				continue
			}
			if err := router.validateGroupReferences(user, &mSpace.CreateSpaceRequest, location.OrganizationID); err != nil {
				res.Updates = append(res.Updates, BulkUpdateItemResponse{ID: mSpace.ID, Success: false})
				continue
			}
			e, ok := router.copyFromRestModel(&mSpace.CreateSpaceRequest)
			if !ok {
				res.Updates = append(res.Updates, BulkUpdateItemResponse{ID: mSpace.ID, Success: false})
				continue
			}
			e.ID = mSpace.ID
			e.LocationID = vars["locationId"]
			if err := router.saveWithApprovers(user, e, &mSpace.CreateSpaceRequest, location.OrganizationID, true); err != nil {
				log.Println(err)
				res.Updates = append(res.Updates, BulkUpdateItemResponse{ID: "", Success: false})
			} else {
				if err := router.applySpaceAttributes(availableAttributes, e, &mSpace.CreateSpaceRequest); err != nil {
					log.Println("Could not apply space attributes:", err)
				}

				if err := router.applyAllowBookers(e, &mSpace.CreateSpaceRequest); err != nil {
					log.Println("Could not apply allow bookers:", err)
				}
				res.Updates = append(res.Updates, BulkUpdateItemResponse{ID: e.ID, Success: true})
			}
		}
	}
	SendJSON(w, res)
}

func (router *SpaceRouter) getAll(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	location, err := GetLocationRepository().GetOne(vars["locationId"])
	if err != nil {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !CanAccessOrg(user, location.OrganizationID) {
		SendForbidden(w)
		return
	}
	if !CheckLocationVisible(w, r, user, location) {
		return
	}
	list, err := GetSpaceRepository().GetAll(location.ID)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	spaceIds := []string{}
	for _, e := range list {
		spaceIds = append(spaceIds, e.ID)
	}
	attributes, err := GetSpaceAttributeValueRepository().GetAllForEntityList(spaceIds, SpaceAttributeValueEntityTypeSpace)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	approvers, err := GetSpaceRepository().GetAllApproversForSpaceList(spaceIds)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	allowedBookers, err := GetSpaceRepository().GetAllAllowedBookersForSpaceList(spaceIds)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	spacesWithImage, err := GetSpaceImageRepository().GetSpaceIDsWithImage(spaceIds, location.OrganizationID)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	res := []*GetSpaceResponse{}
	for _, e := range list {
		m := router.copyToRestModel(e, attributes, approvers, allowedBookers)
		m.HasImage = spacesWithImage[e.ID]
		res = append(res, m)
	}
	if err := router.appendUserApprovers(user, location.OrganizationID, spaceIds, res); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	SendJSON(w, res)
}

func (router *SpaceRouter) update(w http.ResponseWriter, r *http.Request) {
	var m CreateSpaceRequest
	if UnmarshalValidateBody(r, &m) != nil {
		SendBadRequest(w)
		return
	}
	vars := mux.Vars(r)
	existing, err := GetSpaceRepository().GetOne(vars["id"])
	if err != nil || existing.LocationID != vars["locationId"] {
		SendNotFound(w)
		return
	}
	e, ok := router.copyFromRestModel(&m)
	if !ok {
		SendBadRequest(w)
		return
	}
	e.ID = vars["id"]
	e.LocationID = vars["locationId"]
	location, err := GetLocationRepository().GetOne(e.LocationID)
	if err != nil {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	if err := service.GetSpaceService().ValidateApprovers(user, location.OrganizationID, nil, spaceApproverUserIDs(&m)); err != nil {
		SendBadRequest(w)
		return
	}
	if err := router.saveWithApprovers(user, e, &m, location.OrganizationID, false); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	availableAttributes, err := GetSpaceAttributeRepository().GetAll(location.OrganizationID)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	router.applySpaceAttributes(availableAttributes, e, &m)
	SendUpdated(w)
}

func (router *SpaceRouter) delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	e, err := GetSpaceRepository().GetOne(vars["id"])
	if err != nil {
		SendNotFound(w)
		return
	}
	location, err := GetLocationRepository().GetOne(e.LocationID)
	if err != nil {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	if err := GetSpaceRepository().Delete(e); err != nil {
		SendInternalServerError(w)
		return
	}
	SendUpdated(w)
}

func (router *SpaceRouter) create(w http.ResponseWriter, r *http.Request) {
	var m CreateSpaceRequest
	if UnmarshalValidateBody(r, &m) != nil {
		SendBadRequest(w)
		return
	}
	vars := mux.Vars(r)
	e, ok := router.copyFromRestModel(&m)
	if !ok {
		SendBadRequest(w)
		return
	}
	e.LocationID = vars["locationId"]
	location, err := GetLocationRepository().GetOne(e.LocationID)
	if err != nil {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	if err := service.GetSpaceService().ValidateApprovers(user, location.OrganizationID, nil, spaceApproverUserIDs(&m)); err != nil {
		SendBadRequest(w)
		return
	}
	if err := router.saveWithApprovers(user, e, &m, location.OrganizationID, false); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	availableAttributes, err := GetSpaceAttributeRepository().GetAll(location.OrganizationID)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	router.applySpaceAttributes(availableAttributes, e, &m)
	SendCreated(w, e.ID)
}

func (router *SpaceRouter) applySpaceAttributes(availableAttributes []*SpaceAttribute, space *Space, m *CreateSpaceRequest) error {
	existingSpaceAttributes, err := GetSpaceAttributeValueRepository().GetAllForEntity(space.ID, SpaceAttributeValueEntityTypeSpace)
	if err != nil {
		return err
	}
	// Check deletes
	for _, attribute := range existingSpaceAttributes {
		found := false
		for _, mAttribute := range m.Attributes {
			if attribute.AttributeID == mAttribute.AttributeID {
				found = true
				break
			}
		}
		if !found {
			if err := GetSpaceAttributeValueRepository().Delete(attribute.AttributeID, space.ID, SpaceAttributeValueEntityTypeSpace); err != nil {
				return err
			}
		}
	}
	// Check creates / updates
	for _, mAttribute := range m.Attributes {
		// Check if attribute is valid
		found := false
		for _, availableAttribute := range availableAttributes {
			if availableAttribute.ID == mAttribute.AttributeID {
				found = true
				break
			}
		}
		if found {
			if err := GetSpaceAttributeValueRepository().Set(mAttribute.AttributeID, space.ID, SpaceAttributeValueEntityTypeSpace, mAttribute.Value); err != nil {
				return err
			}
		}
	}
	return nil
}

func spaceApproverUserIDs(m *CreateSpaceRequest) []string {
	if m.ApproverUserIDs == nil {
		return nil
	}
	return *m.ApproverUserIDs
}

// validateGroupReferences checks that all groups referenced by the request
// (approvers and allowed bookers) belong to the space's organization.
func (router *SpaceRouter) validateGroupReferences(user *User, m *CreateSpaceRequest, organizationID string) error {
	if err := service.GetSpaceService().ValidateApprovers(user, organizationID, m.ApproverGroupIDs, spaceApproverUserIDs(m)); err != nil {
		return err
	}
	ok, err := service.GetGroupService().ValidateGroupsInOrg(organizationID, m.AllowedBookerGroupIDs)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("one or more allowed booker groups do not exist or do not belong to the organization")
	}
	return nil
}

func (router *SpaceRouter) saveWithApprovers(user *User, space *Space, m *CreateSpaceRequest, organizationID string, bulk bool) error {
	// Bulk updates historically replace groups even when the field is omitted.
	var groups []string
	if bulk {
		groups = m.ApproverGroupIDs
		if groups == nil {
			groups = []string{}
		}
	}
	// Single-space endpoints historically ignore group assignments. Keep that
	// contract so older clients sending a default [] cannot erase existing groups.
	return service.GetSpaceService().SaveWithApprovers(user, organizationID, space, groups, spaceApproverUserIDs(m))
}

func (router *SpaceRouter) applyAllowBookers(space *Space, m *CreateSpaceRequest) error {
	existingAllowBookers, err := GetSpaceRepository().GetAllowedBookersGroupIDs(space)
	if err != nil {
		return err
	}
	// Check deletes
	removes := []string{}
	for _, allowBooker := range existingAllowBookers {
		found := false
		for _, mAllowBooker := range m.AllowedBookerGroupIDs {
			if allowBooker == mAllowBooker {
				found = true
				break
			}
		}
		if !found {
			removes = append(removes, allowBooker)
		}
	}
	// Check creates
	adds := []string{}
	for _, mAllowBooker := range m.AllowedBookerGroupIDs {
		found := false
		for _, allowBooker := range existingAllowBookers {
			if allowBooker == mAllowBooker {
				found = true
				break
			}
		}
		if !found {
			adds = append(adds, mAllowBooker)
		}
	}
	if err := GetSpaceRepository().AddAllowedBookers(space, adds); err != nil {
		return err
	}
	if err := GetSpaceRepository().RemoveAllowedBookers(space, removes); err != nil {
		return err
	}
	return nil
}

func (router *SpaceRouter) addApprovers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	location, err := GetLocationRepository().GetOne(vars["locationId"])
	if err != nil {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	e, err := GetSpaceRepository().GetOne(vars["id"])
	if err != nil || e.LocationID != location.ID {
		SendNotFound(w)
		return
	}
	var approvers []string
	if UnmarshalBody(r, &approvers) != nil {
		SendBadRequest(w)
		return
	}
	ok, err := GetGroupRepository().GroupsExistAndBelongToOrg(location.OrganizationID, approvers)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	if !ok {
		SendBadRequest(w)
		return
	}
	if err := GetSpaceRepository().AddApprovers(e, approvers); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	SendUpdated(w)
}

func (router *SpaceRouter) removeApprovers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	location, err := GetLocationRepository().GetOne(vars["locationId"])
	if err != nil {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	e, err := GetSpaceRepository().GetOne(vars["id"])
	if err != nil || e.LocationID != location.ID {
		SendNotFound(w)
		return
	}
	var approvers []string
	if UnmarshalBody(r, &approvers) != nil {
		SendBadRequest(w)
		return
	}
	if err := GetSpaceRepository().RemoveApprovers(e, approvers); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	SendUpdated(w)
}

func (router *SpaceRouter) getApprovers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	location, err := GetLocationRepository().GetOne(vars["locationId"])
	if err != nil {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	e, err := GetSpaceRepository().GetOne(vars["id"])
	if err != nil || e.LocationID != location.ID {
		SendNotFound(w)
		return
	}
	approvers, err := GetSpaceRepository().GetApproverGroupIDs(e.ID)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	groups, err := GetGroupRepository().GetAllByIDs(approvers)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	gr := &GroupRouter{}
	res := []*GetGroupResponse{}
	for _, e := range groups {
		m := gr.copyToRestModel(e)
		res = append(res, m)
	}
	SendJSON(w, res)
}

func (router *SpaceRouter) addAllowedBookers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	location, err := GetLocationRepository().GetOne(vars["locationId"])
	if err != nil {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	e, err := GetSpaceRepository().GetOne(vars["id"])
	if err != nil || e.LocationID != location.ID {
		SendNotFound(w)
		return
	}
	var approvers []string
	if UnmarshalBody(r, &approvers) != nil {
		SendBadRequest(w)
		return
	}
	ok, err := GetGroupRepository().GroupsExistAndBelongToOrg(location.OrganizationID, approvers)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	if !ok {
		SendBadRequest(w)
		return
	}
	if err := GetSpaceRepository().AddAllowedBookers(e, approvers); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	SendUpdated(w)
}

func (router *SpaceRouter) removeAllowedBookers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	location, err := GetLocationRepository().GetOne(vars["locationId"])
	if err != nil {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	e, err := GetSpaceRepository().GetOne(vars["id"])
	if err != nil || e.LocationID != location.ID {
		SendNotFound(w)
		return
	}
	var approvers []string
	if UnmarshalBody(r, &approvers) != nil {
		SendBadRequest(w)
		return
	}
	if err := GetSpaceRepository().RemoveAllowedBookers(e, approvers); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	SendUpdated(w)
}

func (router *SpaceRouter) getAllowedBookers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	location, err := GetLocationRepository().GetOne(vars["locationId"])
	if err != nil {
		SendBadRequest(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, location.OrganizationID, PermissionAreas, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	e, err := GetSpaceRepository().GetOne(vars["id"])
	if err != nil || e.LocationID != location.ID {
		SendNotFound(w)
		return
	}
	approvers, err := GetSpaceRepository().GetAllowedBookersGroupIDs(e)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	groups, err := GetGroupRepository().GetAllByIDs(approvers)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	gr := &GroupRouter{}
	res := []*GetGroupResponse{}
	for _, e := range groups {
		m := gr.copyToRestModel(e)
		res = append(res, m)
	}
	SendJSON(w, res)
}

// getSpaceAndLocation loads the space and its location from the route. It
// writes a 404 and returns false if either does not exist or the space does
// not belong to the location.
func (router *SpaceRouter) getSpaceAndLocation(w http.ResponseWriter, r *http.Request) (*Space, *Location, bool) {
	vars := mux.Vars(r)
	space, err := GetSpaceRepository().GetOne(vars["id"])
	if err != nil || space.LocationID != vars["locationId"] {
		SendNotFound(w)
		return nil, nil, false
	}
	location, err := GetLocationRepository().GetOne(space.LocationID)
	if err != nil {
		SendNotFound(w)
		return nil, nil, false
	}
	return space, location, true
}

func sendSpaceImageError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrSpaceImageForbidden):
		SendForbidden(w)
	case errors.Is(err, service.ErrSpaceImageNotEnabled):
		SendPaymentRequired(w)
	case errors.Is(err, service.ErrSpaceImageNotFound):
		SendNotFound(w)
	case errors.Is(err, service.ErrSpaceImageTooLarge):
		SendBadRequestCode(w, ResponseCodeSpaceImageTooLarge)
	case errors.Is(err, service.ErrSpaceImageInvalidFormat):
		SendBadRequestCode(w, ResponseCodeSpaceImageInvalidFormat)
	default:
		log.Println(err)
		SendInternalServerError(w)
	}
}

func (router *SpaceRouter) getImage(w http.ResponseWriter, r *http.Request) {
	space, location, ok := router.getSpaceAndLocation(w, r)
	if !ok {
		return
	}
	e, err := service.GetSpaceService().GetImage(GetRequestUser(r), location, space, IsBookingContextRequest(r))
	if err != nil {
		sendSpaceImageError(w, err)
		return
	}
	SendJSON(w, &GetSpaceImageResponse{
		Width:    e.Width,
		Height:   e.Height,
		MimeType: e.MimeType,
		Data:     base64.StdEncoding.EncodeToString(e.Data),
	})
}

func (router *SpaceRouter) setImage(w http.ResponseWriter, r *http.Request) {
	space, location, ok := router.getSpaceAndLocation(w, r)
	if !ok {
		return
	}
	// Read one byte past the limit so the service can tell an oversized upload apart.
	data, err := io.ReadAll(io.LimitReader(r.Body, service.SpaceImageMaxBytes+1))
	if err != nil {
		SendBadRequest(w)
		return
	}
	if err := service.GetSpaceService().SetImage(GetRequestUser(r), location, space, data); err != nil {
		sendSpaceImageError(w, err)
		return
	}
	SendUpdated(w)
}

func (router *SpaceRouter) deleteImage(w http.ResponseWriter, r *http.Request) {
	space, location, ok := router.getSpaceAndLocation(w, r)
	if !ok {
		return
	}
	if err := service.GetSpaceService().DeleteImage(GetRequestUser(r), location, space); err != nil {
		sendSpaceImageError(w, err)
		return
	}
	SendUpdated(w)
}

func (router *SpaceRouter) copyFromRestModel(m *CreateSpaceRequest) (*Space, bool) {
	blockedFrom, blockedUntil, ok := parseBlockedPeriod(m.BlockedFrom, m.BlockedUntil)
	if !ok {
		return nil, false
	}
	e := &Space{}
	e.Name = m.Name
	e.X = m.X
	e.Y = m.Y
	e.Width = m.Width
	e.Height = m.Height
	e.Rotation = m.Rotation
	e.RequireSubject = m.RequireSubject
	e.Enabled = m.Enabled
	e.KioskEnabled = m.KioskEnabled
	e.Shape = m.Shape
	e.FontSize = m.FontSize
	e.PublicBookingEnabled = m.PublicBookingEnabled
	e.BlockedFrom = blockedFrom
	e.BlockedUntil = blockedUntil
	return e, true
}

func (router *SpaceRouter) copyToRestModel(e *Space, attributes []*SpaceAttributeValue, approvers, allowedBookers []*SpaceGroup) *GetSpaceResponse {
	m := &GetSpaceResponse{}
	m.ID = e.ID
	m.LocationID = e.LocationID
	m.Name = e.Name
	m.X = e.X
	m.Y = e.Y
	m.Width = e.Width
	m.Height = e.Height
	m.Rotation = e.Rotation
	m.RequireSubject = e.RequireSubject
	m.Enabled = e.Enabled
	m.KioskEnabled = e.KioskEnabled
	m.Shape = e.Shape
	m.FontSize = e.FontSize
	m.PublicBookingEnabled = e.PublicBookingEnabled
	m.BlockedFrom = formatDateOnly(e.BlockedFrom)
	m.BlockedUntil = formatDateOnly(e.BlockedUntil)
	if attributes != nil {
		m.Attributes = []SpaceAttributeValueRequest{}
		for _, attribute := range attributes {
			if attribute.EntityType == SpaceAttributeValueEntityTypeSpace {
				if attribute.EntityID == e.ID {
					m.Attributes = append(m.Attributes, SpaceAttributeValueRequest{AttributeID: attribute.AttributeID, Value: attribute.Value})
				}
			}
		}
	}
	if approvers != nil {
		m.ApproverGroupIDs = []string{}
		for _, approver := range approvers {
			if approver.SpaceID == e.ID {
				m.ApproverGroupIDs = append(m.ApproverGroupIDs, approver.GroupID)
			}
		}
	}
	if allowedBookers != nil {
		m.AllowedBookerGroupIDs = []string{}
		for _, allowedBooker := range allowedBookers {
			if allowedBooker.SpaceID == e.ID {
				m.AllowedBookerGroupIDs = append(m.AllowedBookerGroupIDs, allowedBooker.GroupID)
			}
		}
	}
	return m
}

func (router *SpaceRouter) appendAttributesToRestModel(m *GetSpaceResponse, attributes []*SpaceAttributeValue) {
	if attributes != nil {
		m.Attributes = []SpaceAttributeValueRequest{}
		for _, attribute := range attributes {
			if attribute.EntityType == SpaceAttributeValueEntityTypeSpace {
				if attribute.EntityID == m.ID {
					m.Attributes = append(m.Attributes, SpaceAttributeValueRequest{AttributeID: attribute.AttributeID, Value: attribute.Value})
				}
			}
		}
	}
}

func (router *SpaceRouter) appendUserApprovers(user *User, orgID string, spaceIDs []string, models []*GetSpaceResponse) error {
	assignments, err := service.GetSpaceService().GetUserApproversForSpaces(user, orgID, spaceIDs)
	if err != nil || assignments == nil {
		return err
	}
	bySpace := map[string]*GetSpaceResponse{}
	for _, model := range models {
		ids := []string{}
		model.ApproverUserIDs = &ids
		bySpace[model.ID] = model
	}
	for _, a := range assignments {
		if model := bySpace[a.SpaceID]; model != nil {
			*model.ApproverUserIDs = append(*model.ApproverUserIDs, a.UserID)
			model.ApproverUsers = append(model.ApproverUsers, &GetUserSearchResponse{ID: a.UserID, Email: a.Email, Firstname: a.Firstname, Lastname: a.Lastname})
		}
	}
	return nil
}
