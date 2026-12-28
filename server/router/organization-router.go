package router

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/config"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	"github.com/seatsurfing/seatsurfing/server/service"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

type OrganizationRouter struct {
}

type CreateOrganizationRequest struct {
	Name      string `json:"name" validate:"required,min=2,max=64"`
	Firstname string `json:"firstname" validate:"required,min=2,max=64"`
	Lastname  string `json:"lastname" validate:"required,min=2,max=64"`
	Email     string `json:"email" validate:"required,email,max=128"`
	Language  string `json:"language" validate:"required,max=5"`
}

type GetOrganizationResponse struct {
	ID string `json:"id"`
	CreateOrganizationRequest
}

type GetDomainResponse struct {
	DomainName  string     `json:"domain"`
	Active      bool       `json:"active"`
	VerifyToken string     `json:"verifyToken"`
	Primary     bool       `json:"primary"`
	Accessible  bool       `json:"accessible"`
	AccessCheck *time.Time `json:"accessCheck"`
}

type ChangeOrgEmailPayload struct {
	OrgID string `json:"orgId" validate:"required,uuid"`
	Email string `json:"email" validate:"required,email,max=256"`
	Code  int    `json:"code" validate:"required,numeric,len=6"`
}

type ChangeOrgEmailResponse struct {
	VerifyUUID string `json:"verifyUuid"`
}

type ChangeEmailAddressVerifyRequest struct {
	Code string `json:"code" validate:"required,numeric,len=6"`
}

type CompleteOrgDeletionRequest struct {
	Code string `json:"code" validate:"required,numeric,len=6"`
}

type DeleteOrgResponse struct {
	Code string `json:"code"`
}

type AuthStateOrgDeletionRequestPayload struct {
	OrganizationID string `json:"organizationId" validate:"required,uuid"`
	UserID         string `json:"userId" validate:"required,uuid"`
	Code           string `json:"code" validate:"required,numeric,len=6"`
	Attempts       int    `json:"attempts,omitempty"`
}

func (router *OrganizationRouter) SetupRoutes(s *mux.Router) {
	s.HandleFunc("/domain/verify/{domain}", router.getDomainAccessibilityToken).Methods("GET")
	s.HandleFunc("/domain/{domain}", router.getOrgForDomain).Methods("GET")
	s.HandleFunc("/{id}/domain/", router.getDomains).Methods("GET")
	s.HandleFunc("/{id}/domain/{domain}/verify", router.verifyDomain).Methods("POST")
	s.HandleFunc("/{id}/domain/{domain}/primary", router.setPrimaryDomain).Methods("POST")
	s.HandleFunc("/{id}/domain/{domain}", router.removeDomain).Methods("DELETE")
	s.HandleFunc("/{id}/domain/{domain}", router.addDomain).Methods("POST")
	s.HandleFunc("/{id}/verifyemail/{uuid}", router.verifyEmail).Methods("POST")
	s.HandleFunc("/{id}", router.getOne).Methods("GET")
	s.HandleFunc("/{id}", router.update).Methods("PUT")
	s.HandleFunc("/{id}", router.delete).Methods("DELETE")
	s.HandleFunc("/deleteorg/{id}", router.completeOrgDeletion).Methods("POST")
}

func (router *OrganizationRouter) getDomainAccessibilityToken(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]
	if domain == "" {
		SendBadRequest(w)
		return
	}
	// Check if domain exists in activated state in ANY org already
	org, err := GetOrganizationRepository().GetOneByDomain(domain)
	if err != nil || org == nil {
		SendNotFound(w)
		return
	}
	res := &DomainAccessibilityPayload{
		Domain: domain,
		OrgID:  org.ID,
		Status: "ok",
	}
	SendJSON(w, res)
}

func (router *OrganizationRouter) getOrgForDomain(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	e, err := GetOrganizationRepository().GetOneByDomain(vars["domain"])
	if e == nil || err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	res := &GetOrganizationResponse{}
	res.ID = e.ID
	res.Name = e.Name
	SendJSON(w, res)
}

func (router *OrganizationRouter) getOne(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	e, err := GetOrganizationRepository().GetOne(vars["id"])
	if err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, e.ID, PermissionOrgSettings, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	res := router.copyToRestModel(e)
	SendJSON(w, res)
}

func (router *OrganizationRouter) getDomains(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	e, err := GetOrganizationRepository().GetOne(vars["id"])
	if err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, e.ID, PermissionOrgSettings, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	list, err := GetOrganizationRepository().GetDomains(e)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	res := []*GetDomainResponse{}
	for _, domain := range list {
		item := &GetDomainResponse{
			DomainName:  domain.DomainName,
			Active:      domain.Active,
			VerifyToken: domain.VerifyToken,
			Primary:     domain.Primary,
			Accessible:  domain.Accessible,
			AccessCheck: domain.AccessCheck,
		}
		res = append(res, item)
	}
	SendJSON(w, res)
}

func (router *OrganizationRouter) addDomain(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	e, err := GetOrganizationRepository().GetOne(vars["id"])
	if err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, e.ID, PermissionOrgSettings, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	featureCustomDomains, _ := GetSettingsRepository().GetBool(e.ID, SettingFeatureCustomDomains.Name)
	if !featureCustomDomains {
		SendPaymentRequired(w)
		return
	}
	domainName := strings.TrimSpace(strings.ToLower(vars["domain"]))
	if !ValidateDomain(domainName) {
		SendBadRequest(w)
		return
	}
	// Check if domain is special
	if strings.HasSuffix(domainName, ".seatsurfing.app") || strings.HasSuffix(domainName, ".seatsurfing.io") {
		SendBadRequest(w)
		return
	}
	// Check if domain exists in this org already
	domain, _ := GetOrganizationRepository().GetDomain(e, domainName)
	if domain != nil {
		SendAlreadyExists(w)
		return
	}
	// Check if domain exists in activated state in ANY org already
	someOrg, _ := GetOrganizationRepository().GetOneByDomain(domainName)
	if someOrg != nil {
		SendAlreadyExists(w)
		return
	}

	// when DOMAIN_VERIFICATION is off (self-hosted default) there is
	// no point in a TXT ownership challenge: the domain is active and accessible right away.
	domainVerification := GetConfig().DomainVerification
	err = GetOrganizationRepository().AddDomainWithAccessibility(e, domainName, !domainVerification, !domainVerification)
	if err != nil {
		log.Println(err)
		SendAlreadyExists(w)
		return
	}
	router.ensureOrgHasPrimaryDomain(e, domainName)
	SendCreated(w, domainName)
}

func (router *OrganizationRouter) verifyEmail(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	e, err := GetOrganizationRepository().GetOne(vars["id"])
	if err != nil || e == nil {
		SendNotFound(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, e.ID, PermissionOrgSettings, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}

	// Serialize with confirmation replacement and other verifications for
	// this organization, so a confirmation is consumed at most once and a
	// delayed request cannot overwrite a subsequently verified address.
	releaseLock, err := AcquireOrgEmailChangeLock(e.ID)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	defer releaseLock()

	// Re-load inside the lock so the update below cannot clobber a
	// concurrently verified address.
	e, err = GetOrganizationRepository().GetOne(vars["id"])
	if err != nil || e == nil {
		SendNotFound(w)
		return
	}
	authState, err := GetAuthStateRepository().GetOneActive(vars["uuid"])
	if err != nil || authState == nil {
		SendNotFound(w)
		return
	}
	if authState.AuthStateType != AuthChangeOrgEmail {
		SendNotFound(w)
		return
	}
	// Confirmations are bound to the organization; states issued before
	// binding was introduced have no key and are refused.
	if authState.Key != e.ID {
		SendNotFound(w)
		return
	}
	var m ChangeEmailAddressVerifyRequest
	if err := UnmarshalValidateBody(r, &m); err != nil {
		SendBadRequest(w)
		return
	}
	var authStatePayload ChangeOrgEmailPayload
	if err := json.Unmarshal([]byte(authState.Payload), &authStatePayload); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	if authStatePayload.OrgID != e.ID {
		log.Println("AuthState payload does not match organization ID")
		SendNotFound(w)
		return
	}
	if strconv.Itoa(authStatePayload.Code) != m.Code {
		log.Println("Invalid verification code")
		SendNotFound(w)
		return
	}
	e.ContactEmail = authStatePayload.Email
	if err := GetOrganizationRepository().Update(e); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	// The confirmation is single-use.
	GetAuthStateRepository().Delete(authState)
	SendUpdated(w)
}

func (router *OrganizationRouter) verifyDomain(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	e, err := GetOrganizationRepository().GetOne(vars["id"])
	if err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, e.ID, PermissionOrgSettings, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	domain, err := GetOrganizationRepository().GetDomain(e, vars["domain"])
	if err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	if domain.Active {
		return
	}
	// Check if domain exists in activated state in ANY org already
	someOrg, _ := GetOrganizationRepository().GetOneByDomain(vars["domain"])
	if someOrg != nil {
		SendAlreadyExists(w)
		return
	}
	// With DOMAIN_VERIFICATION off, activate without a TXT ownership challenge.
	// This also covers domains added before the setting was turned off.
	if !GetConfig().DomainVerification {
		if err := GetOrganizationRepository().ActivateDomainAsAccessible(e, domain.DomainName); err != nil {
			log.Println(err)
			SendInternalServerError(w)
			return
		}
		SendUpdated(w)
		return
	}
	if !IsValidTXTRecord(domain.DomainName, domain.VerifyToken) {
		SendBadRequest(w)
		return
	}
	err = GetOrganizationRepository().ActivateDomain(e, domain.DomainName)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	SendUpdated(w)
}

func (router *OrganizationRouter) setPrimaryDomain(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	e, err := GetOrganizationRepository().GetOne(vars["id"])
	if err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, e.ID, PermissionOrgSettings, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	domain, err := GetOrganizationRepository().GetDomain(e, vars["domain"])
	if err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	if !domain.Active {
		SendBadRequest(w)
		return
	}
	GetOrganizationRepository().SetPrimaryDomain(e, vars["domain"])
	SendUpdated(w)
}

func (router *OrganizationRouter) removeDomain(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	org, err := GetOrganizationRepository().GetOne(vars["id"])
	if err != nil {
		log.Println(err)
		SendNotFound(w)
		return
	}
	user := GetRequestUser(r)
	if !HasPermission(user, org.ID, PermissionOrgSettings, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	// prevent removing signup domain
	if strings.HasSuffix(vars["domain"], ".seatsurfing.app") {
		SendForbidden(w)
		return
	}
	domains, err := GetOrganizationRepository().GetDomains(org)
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	if len(domains) <= 1 {
		SendBadRequest(w)
		return
	}
	err = GetOrganizationRepository().RemoveDomain(org, vars["domain"])
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	router.ensureOrgHasPrimaryDomain(org, "")
	SendUpdated(w)
}

func (router *OrganizationRouter) update(w http.ResponseWriter, r *http.Request) {
	user := GetRequestUser(r)
	vars := mux.Vars(r)
	if !HasPermission(user, vars["id"], PermissionOrgSettings, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	var m CreateOrganizationRequest
	if UnmarshalValidateBody(r, &m) != nil {
		SendBadRequest(w)
		return
	}
	if !isValidCreateOrganizationRequest(&m) {
		SendBadRequest(w)
		return
	}
	// Serialize confirmation replacement and verification for this
	// organization, so overlapping requests cannot leave multiple
	// confirmations active.
	releaseLock, err := AcquireOrgEmailChangeLock(vars["id"])
	if err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	defer releaseLock()

	e, err := GetOrganizationRepository().GetOne(vars["id"])
	if err != nil {
		SendNotFound(w)
		return
	}
	eIncoming := router.copyFromRestModel(&m)
	e.Name = eIncoming.Name
	e.Language = eIncoming.Language
	e.ContactFirstname = eIncoming.ContactFirstname
	e.ContactLastname = eIncoming.ContactLastname

	res := &ChangeOrgEmailResponse{
		VerifyUUID: "",
	}
	// Any update request supersedes pending confirmations: a code sent to
	// a previous (e.g. mistyped) address must not stay valid, even when the
	// administrator restores the currently persisted address.
	if err := service.RevokeOrgEmailChangeStates(e.ID); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	if !strings.EqualFold(e.ContactEmail, eIncoming.ContactEmail) {
		payload := &ChangeOrgEmailPayload{
			OrgID: e.ID,
			Email: eIncoming.ContactEmail,
			Code:  GetRandomNumber(100000, 999999), // Random 6-digit code
		}
		json, _ := json.Marshal(payload)
		authState := &AuthState{
			AuthStateType: AuthChangeOrgEmail,
			Payload:       string(json),
			Expiry:        time.Now().Add(time.Minute * 5),
			Key:           e.ID,
		}
		if err := GetAuthStateRepository().Create(authState); err != nil {
			log.Println(err)
			SendInternalServerError(w)
			return
		}
		res.VerifyUUID = authState.ID
		if err := router.sendVerifyEmailAddressEmail(e, eIncoming.ContactEmail, strconv.Itoa(payload.Code)); err != nil {
			log.Println(err)
			SendInternalServerError(w)
			return
		}
	} else {
		e.ContactEmail = eIncoming.ContactEmail
	}
	if err := GetOrganizationRepository().Update(e); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}
	SendJSON(w, res)
}

func (router *OrganizationRouter) sendVerifyEmailAddressEmail(org *Organization, newEmail string, code string) error {
	vars := map[string]string{
		"recipientName":  org.ContactFirstname + " " + org.ContactLastname,
		"recipientEmail": newEmail,
		"code":           code,
	}
	return SendEmailWithOrg(&MailAddress{Address: newEmail}, GetEmailTemplatePathChangeEmailAddress(), org.Language, vars, org.ID)
}

func (router *OrganizationRouter) delete(w http.ResponseWriter, r *http.Request) {
	user := GetRequestUser(r)
	vars := mux.Vars(r)

	if !HasPermission(user, vars["id"], PermissionOrgSettings, PermissionLevelAdmin) {
		SendForbidden(w)
		return
	}
	if !GetConfig().AllowOrgDelete {
		SendForbidden(w)
		return
	}

	e, err := GetOrganizationRepository().GetOne(vars["id"])
	if err != nil {
		SendNotFound(w)
		return
	}

	// send confirmation mail
	code := strconv.Itoa(GetRandomNumber(100000, 999999)) // Random 6-digit code
	payload := &AuthStateOrgDeletionRequestPayload{
		OrganizationID: e.ID,
		UserID:         user.ID,
		Code:           code,
	}
	authState := &AuthState{
		Expiry:        time.Now().Add(time.Hour * 1),
		AuthStateType: AuthDeleteOrg,
		Payload:       marshalAuthStateOrgDeletionRequestPayload(payload),
		Key:           user.ID,
	}
	GetAuthStateRepository().Create(authState)
	if err := router.SendOrgConfirmDeleteOrgEmail(user, authState.ID, e); err != nil {
		log.Printf("Sending confirm org delete email failed: %s\n", err)
		SendInternalServerError(w)
		return
	}

	res := DeleteOrgResponse{
		Code: code,
	}
	SendJSON(w, res)
}

func marshalAuthStateOrgDeletionRequestPayload(payload *AuthStateOrgDeletionRequestPayload) string {
	json, _ := json.Marshal(payload)
	return string(json)
}

func unmarshalAuthStateOrgDeletionRequestPayload(payload string) *AuthStateOrgDeletionRequestPayload {
	var o *AuthStateOrgDeletionRequestPayload
	json.Unmarshal([]byte(payload), &o)
	return o
}

func (router *OrganizationRouter) completeOrgDeletion(w http.ResponseWriter, r *http.Request) {
	if !GetConfig().AllowOrgDelete {
		SendNotFound(w)
		return
	}
	var m CompleteOrgDeletionRequest
	if UnmarshalValidateBody(r, &m) != nil {
		SendBadRequest(w)
		return
	}

	// test auth state
	vars := mux.Vars(r)
	authState, err := GetAuthStateRepository().GetOneActive(vars["id"])
	if err != nil {
		SendNotFound(w)
		return
	}
	if authState.AuthStateType != AuthDeleteOrg {
		SendNotFound(w)
		return
	}
	payload := unmarshalAuthStateOrgDeletionRequestPayload(authState.Payload)
	if payload == nil {
		SendNotFound(w)
		return
	}
	if payload.Code != m.Code {
		// Wrong codes are counted and the confirmation is revoked after a
		// few attempts.
		attempts, err := GetAuthStateRepository().IncrementAttempts(authState.ID)
		if err != nil {
			log.Println(err)
			SendInternalServerError(w)
			return
		}
		if attempts >= service.OrgDeletionCodeMaxAttempts {
			if err := GetAuthStateRepository().Delete(authState); err != nil {
				log.Println(err)
				SendInternalServerError(w)
				return
			}
		}
		SendNotFound(w)
		return
	}

	// The confirmation is bound to the administrator who requested the
	// deletion: it may only be completed while that user still exists, is
	// enabled and holds organization settings at admin level in the
	// organization. States issued before this binding existed name no user
	// and are refused.
	requester, err := GetUserRepository().GetOne(payload.UserID)
	if payload.UserID == "" || err != nil || requester == nil ||
		requester.Disabled ||
		requester.OrganizationID != payload.OrganizationID ||
		!HasPermission(requester, payload.OrganizationID, PermissionOrgSettings, PermissionLevelAdmin) {
		// The confirmation is no longer valid; revoke it on first use
		// rather than letting it linger until it expires.
		if err := GetAuthStateRepository().Delete(authState); err != nil {
			log.Println(err)
			SendInternalServerError(w)
			return
		}
		SendNotFound(w)
		return
	}

	// (finally) delete organization
	organization, err := GetOrganizationRepository().GetOne(payload.OrganizationID)
	if organization == nil || err != nil {
		SendNotFound(w)
		return
	}
	GetOrganizationRepository().Delete(organization)
	// The confirmation is single-use.
	if err := GetAuthStateRepository().Delete(authState); err != nil {
		log.Println(err)
		SendInternalServerError(w)
		return
	}

	SendUpdated(w)
}

func (router *OrganizationRouter) SendOrgConfirmDeleteOrgEmail(user *User, ID string, org *Organization) error {
	domain, err := GetOrganizationRepository().GetPrimaryDomain(org)
	if err != nil {
		return err
	}
	vars := map[string]string{
		"recipientName":  user.GetSafeRecipientName(),
		"recipientEmail": user.Email,
		"confirmID":      ID,
		"orgDomain":      FormatURL(domain.DomainName) + "/",
		"orgName":        org.Name,
	}
	language := service.GetMailLanguageService().Resolve(user.ID, org.Language)
	return SendEmailWithOrg(&MailAddress{Address: user.Email}, GetEmailTemplatePathConfirmDeleteOrg(), language, vars, org.ID)
}

func (router *OrganizationRouter) ensureOrgHasPrimaryDomain(e *Organization, favoritePrimaryDomain string) {
	domains, _ := GetOrganizationRepository().GetDomains(e)
	hasPrimary := false
	for _, domain := range domains {
		if domain.Primary {
			hasPrimary = true
			break
		}
	}
	if !hasPrimary {
		if favoritePrimaryDomain != "" {
			GetOrganizationRepository().SetPrimaryDomain(e, favoritePrimaryDomain)
		} else {
			domain, err := GetOrganizationRepository().GetPrimaryDomain(e)
			if err == nil && domain != nil {
				GetOrganizationRepository().SetPrimaryDomain(e, domain.DomainName)
			}
		}
	}
}

func isValidCreateOrganizationRequest(m *CreateOrganizationRequest) bool {
	return IsValidOrgName(m.Name) && ValidateEmail(m.Email) && IsValidHumanName(m.Firstname) && IsValidHumanName(m.Lastname) && IsValidOrgLanguage(m.Language)
}

func (router *OrganizationRouter) copyFromRestModel(m *CreateOrganizationRequest) *Organization {
	e := &Organization{}
	e.Name = m.Name
	e.ContactFirstname = m.Firstname
	e.ContactLastname = m.Lastname
	e.ContactEmail = m.Email
	e.Language = m.Language
	return e
}

func (router *OrganizationRouter) copyToRestModel(e *Organization) *GetOrganizationResponse {
	m := &GetOrganizationResponse{}
	m.ID = e.ID
	m.Name = e.Name
	m.Firstname = e.ContactFirstname
	m.Lastname = e.ContactLastname
	m.Email = e.ContactEmail
	m.Language = e.Language
	return m
}
