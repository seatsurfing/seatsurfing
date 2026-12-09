package router

import (
	"errors"
	"log"
	"net/http"

	"github.com/gorilla/mux"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	"github.com/seatsurfing/seatsurfing/server/service"
)

type SpaceAttributeRouter struct {
}

type CreateSpaceAttributeRequest struct {
	Label              string `json:"label" validate:"required,max=256"`
	Type               int    `json:"type" validate:"oneof=1 2 3"`
	SpaceApplicable    bool   `json:"spaceApplicable"`
	LocationApplicable bool   `json:"locationApplicable"`
}

type GetSpaceAttributeResponse struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organizationId"`
	CreateSpaceAttributeRequest
}

func (router *SpaceAttributeRouter) SetupRoutes(s *mux.Router) {
	s.HandleFunc("/{id}", router.getOne).Methods("GET")
	s.HandleFunc("/{id}", router.update).Methods("PUT")
	s.HandleFunc("/{id}", router.delete).Methods("DELETE")
	s.HandleFunc("/", router.create).Methods("POST")
	s.HandleFunc("/", router.getAll).Methods("GET")
}

func (router *SpaceAttributeRouter) getOne(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	e, err := GetSpaceAttributeRepository().GetOne(vars["id"])
	if err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	user := GetRequestUser(r)
	if !CanAccessOrg(user, e.OrganizationID) {
		SendForbidden(w)
		return
	}
	res := router.copyToRestModel(e)
	SendJSON(w, res)
}

func (router *SpaceAttributeRouter) getAll(w http.ResponseWriter, r *http.Request) {
	user := GetRequestUser(r)
	list, err := GetSpaceAttributeRepository().GetAll(user.OrganizationID)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	res := []*GetSpaceAttributeResponse{}
	for _, e := range list {
		m := router.copyToRestModel(e)
		res = append(res, m)
	}
	SendJSON(w, res)
}

func (router *SpaceAttributeRouter) update(w http.ResponseWriter, r *http.Request) {
	var m CreateSpaceAttributeRequest
	if UnmarshalValidateBody(r, &m) != nil {
		SendBadRequest(w)
		return
	}
	if err := service.GetSpaceAttributeService().Update(GetRequestUser(r), mux.Vars(r)["id"], router.copyFromRestModel(&m)); err != nil {
		sendSpaceAttributeError(w, err)
		return
	}
	SendUpdated(w)
}

func (router *SpaceAttributeRouter) delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	e, err := GetSpaceAttributeRepository().GetOne(vars["id"])
	if err != nil {
		SendNotFound(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, e.OrganizationID, PermissionSpaceAttributes, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	if err := GetSpaceAttributeRepository().Delete(e); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	SendUpdated(w)
}

func (router *SpaceAttributeRouter) create(w http.ResponseWriter, r *http.Request) {
	var m CreateSpaceAttributeRequest
	if UnmarshalValidateBody(r, &m) != nil {
		SendBadRequest(w)
		return
	}
	e, err := service.GetSpaceAttributeService().Create(GetRequestUser(r), router.copyFromRestModel(&m))
	if err != nil {
		sendSpaceAttributeError(w, err)
		return
	}
	SendCreated(w, e.ID)
}

func sendSpaceAttributeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrSpaceAttributeForbidden):
		SendForbidden(w)
	case errors.Is(err, service.ErrSpaceAttributeNotFound):
		SendNotFound(w)
	case errors.Is(err, service.ErrSpaceAttributeInvalid):
		SendBadRequest(w)
	case errors.Is(err, service.ErrSpaceAttributeLabelAlreadyExists):
		SendAlreadyExistsCode(w, ResponseCodeSpaceAttributeLabelAlreadyExists)
	default:
		log.Println(err)
		SendInternalServerError(w)
	}
}

func (router *SpaceAttributeRouter) copyFromRestModel(m *CreateSpaceAttributeRequest) *service.SpaceAttributeInput {
	return &service.SpaceAttributeInput{
		Label:              m.Label,
		Type:               SettingType(m.Type),
		SpaceApplicable:    m.SpaceApplicable,
		LocationApplicable: m.LocationApplicable,
	}
}

func (router *SpaceAttributeRouter) copyToRestModel(e *SpaceAttribute) *GetSpaceAttributeResponse {
	m := &GetSpaceAttributeResponse{}
	m.ID = e.ID
	m.OrganizationID = e.OrganizationID
	m.Label = e.Label
	m.Type = int(e.Type)
	m.SpaceApplicable = e.SpaceApplicable
	m.LocationApplicable = e.LocationApplicable
	return m
}
