package repository

import (
	"sync"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/util"
)

type AuthProviderStore struct {
}

var authProviderRepository *AuthProviderStore
var authProviderRepositoryOnce sync.Once

func GetAuthProviderRepository() *AuthProviderStore {
	authProviderRepositoryOnce.Do(func() {
		authProviderRepository = &AuthProviderStore{}
		_, err := GetDatabase().DB().Exec("CREATE TABLE IF NOT EXISTS auth_providers (" +
			"id uuid DEFAULT uuid_generate_v4(), " +
			"organization_id uuid NOT NULL, " +
			"name VARCHAR NOT NULL, " +
			"provider_type INT NOT NULL, " +
			"auth_url VARCHAR NOT NULL, " +
			"token_url VARCHAR NOT NULL, " +
			"auth_style INT NOT NULL, " +
			"scopes VARCHAR NOT NULL, " +
			"userinfo_url VARCHAR NOT NULL, " +
			"userinfo_email_field VARCHAR NOT NULL, " +
			"client_id VARCHAR NOT NULL, " +
			"client_secret VARCHAR NOT NULL, " +
			"PRIMARY KEY (id))")
		if err != nil {
			panic(err)
		}
		_, err = GetDatabase().DB().Exec("CREATE INDEX IF NOT EXISTS idx_auth_providers_organization_id ON auth_providers(organization_id)")
		if err != nil {
			panic(err)
		}
	})
	return authProviderRepository
}

func (r *AuthProviderStore) RunSchemaUpgrade(curVersion, targetVersion int) {
	if curVersion < 17 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE auth_providers " +
			"ADD COLUMN IF NOT EXISTS logout_url VARCHAR NOT NULL DEFAULT ''"); err != nil {
			panic(err)
		}
	}
	if curVersion < 25 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE auth_providers " +
			"ADD COLUMN IF NOT EXISTS profile_page_url VARCHAR NOT NULL DEFAULT '', " +
			"ADD COLUMN IF NOT EXISTS read_only BOOLEAN NOT NULL DEFAULT FALSE"); err != nil {
			panic(err)
		}
	}
	if curVersion < 29 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE auth_providers " +
			"ADD COLUMN IF NOT EXISTS userinfo_firstname_field VARCHAR NOT NULL DEFAULT '', " +
			"ADD COLUMN IF NOT EXISTS userinfo_lastname_field VARCHAR NOT NULL DEFAULT ''"); err != nil {
			panic(err)
		}
	}
	if curVersion < 42 {
		r.encryptExistingClientSecrets()
	}
	if curVersion < 53 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE auth_providers " +
			"ADD COLUMN IF NOT EXISTS userinfo_groups_field VARCHAR NOT NULL DEFAULT ''"); err != nil {
			panic(err)
		}
	}
	if curVersion < 73 {
		if _, err := GetDatabase().DB().Exec("ALTER TABLE auth_providers " +
			"ADD COLUMN IF NOT EXISTS allow_unverified_email BOOLEAN NOT NULL DEFAULT FALSE"); err != nil {
			panic(err)
		}
		// Providers configured before this check existed keep accepting what
		// they accepted so far; an administrator can switch it off.
		if _, err := GetDatabase().DB().Exec("UPDATE auth_providers SET allow_unverified_email = TRUE"); err != nil {
			panic(err)
		}
	}
}

func (r *AuthProviderStore) encryptExistingClientSecrets() {
	rows, err := GetDatabase().DB().Query("SELECT id, client_secret FROM auth_providers")
	if err != nil {
		panic(err)
	}
	type record struct {
		id     string
		secret string
	}
	var records []record
	for rows.Next() {
		var rec record
		if err := rows.Scan(&rec.id, &rec.secret); err != nil {
			panic(err)
		}
		records = append(records, rec)
	}
	rows.Close()
	for _, rec := range records {
		encrypted, err := EncryptString(rec.secret)
		if err != nil {
			panic(err)
		}
		if _, err := GetDatabase().DB().Exec("UPDATE auth_providers SET client_secret = $1 WHERE id = $2", encrypted, rec.id); err != nil {
			panic(err)
		}
	}
}

func (r *AuthProviderStore) Create(e *AuthProvider) error {
	var id string
	err := GetDatabase().DB().QueryRow("INSERT INTO auth_providers "+
		"(organization_id, name, provider_type, auth_url, token_url, auth_style, scopes, userinfo_url, userinfo_email_field, userinfo_firstname_field, userinfo_lastname_field, userinfo_groups_field, client_id, client_secret, logout_url, profile_page_url, read_only, allow_unverified_email) "+
		"VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18) "+
		"RETURNING id",
		e.OrganizationID, e.Name, e.ProviderType, e.AuthURL, e.TokenURL, e.AuthStyle, e.Scopes, e.UserInfoURL, e.UserInfoEmailField, e.UserInfoFirstnameField, e.UserInfoLastnameField, e.UserInfoGroupsField, e.ClientID, e.ClientSecret, e.LogoutURL, e.ProfilePageURL, e.ReadOnly, e.AllowUnverifiedEmail).Scan(&id)
	if err != nil {
		return err
	}
	e.ID = id
	return nil
}

func (r *AuthProviderStore) GetOne(id string) (*AuthProvider, error) {
	e := &AuthProvider{}
	err := GetDatabase().DB().QueryRow("SELECT id, organization_id, name, provider_type, auth_url, token_url, auth_style, scopes, userinfo_url, userinfo_email_field, userinfo_firstname_field, userinfo_lastname_field, userinfo_groups_field, client_id, client_secret, logout_url, profile_page_url, read_only, allow_unverified_email "+
		"FROM auth_providers "+
		"WHERE id = $1",
		id).Scan(&e.ID, &e.OrganizationID, &e.Name, &e.ProviderType, &e.AuthURL, &e.TokenURL, &e.AuthStyle, &e.Scopes, &e.UserInfoURL, &e.UserInfoEmailField, &e.UserInfoFirstnameField, &e.UserInfoLastnameField, &e.UserInfoGroupsField, &e.ClientID, &e.ClientSecret, &e.LogoutURL, &e.ProfilePageURL, &e.ReadOnly, &e.AllowUnverifiedEmail)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *AuthProviderStore) GetOneByOrgId(id string, orgId string) (*AuthProvider, error) {
	e := &AuthProvider{}
	err := GetDatabase().DB().QueryRow("SELECT id, organization_id, name, provider_type, auth_url, token_url, auth_style, scopes, userinfo_url, userinfo_email_field, userinfo_firstname_field, userinfo_lastname_field, userinfo_groups_field, client_id, client_secret, logout_url, profile_page_url, read_only, allow_unverified_email "+
		"FROM auth_providers "+
		"WHERE id = $1 AND organization_id = $2",
		id, orgId).Scan(&e.ID, &e.OrganizationID, &e.Name, &e.ProviderType, &e.AuthURL, &e.TokenURL, &e.AuthStyle, &e.Scopes, &e.UserInfoURL, &e.UserInfoEmailField, &e.UserInfoFirstnameField, &e.UserInfoLastnameField, &e.UserInfoGroupsField, &e.ClientID, &e.ClientSecret, &e.LogoutURL, &e.ProfilePageURL, &e.ReadOnly, &e.AllowUnverifiedEmail)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *AuthProviderStore) GetByName(organizationID string, name string) (*AuthProvider, error) {
	e := &AuthProvider{}
	err := GetDatabase().DB().QueryRow("SELECT id, organization_id, name, provider_type, auth_url, token_url, auth_style, scopes, userinfo_url, userinfo_email_field, userinfo_firstname_field, userinfo_lastname_field, userinfo_groups_field, client_id, client_secret, logout_url, profile_page_url, read_only, allow_unverified_email "+
		"FROM auth_providers "+
		"WHERE organization_id = $1 AND name = $2",
		organizationID, name).Scan(&e.ID, &e.OrganizationID, &e.Name, &e.ProviderType, &e.AuthURL, &e.TokenURL, &e.AuthStyle, &e.Scopes, &e.UserInfoURL, &e.UserInfoEmailField, &e.UserInfoFirstnameField, &e.UserInfoLastnameField, &e.UserInfoGroupsField, &e.ClientID, &e.ClientSecret, &e.LogoutURL, &e.ProfilePageURL, &e.ReadOnly, &e.AllowUnverifiedEmail)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *AuthProviderStore) GetAll(organizationID string) ([]*AuthProvider, error) {
	var result []*AuthProvider
	rows, err := GetDatabase().DB().Query("SELECT id, organization_id, name, provider_type, auth_url, token_url, auth_style, scopes, userinfo_url, userinfo_email_field, userinfo_firstname_field, userinfo_lastname_field, userinfo_groups_field, client_id, client_secret, logout_url, profile_page_url, read_only, allow_unverified_email "+
		"FROM auth_providers "+
		"WHERE organization_id = $1 "+
		"ORDER BY name", organizationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		e := &AuthProvider{}
		err = rows.Scan(&e.ID, &e.OrganizationID, &e.Name, &e.ProviderType, &e.AuthURL, &e.TokenURL, &e.AuthStyle, &e.Scopes, &e.UserInfoURL, &e.UserInfoEmailField, &e.UserInfoFirstnameField, &e.UserInfoLastnameField, &e.UserInfoGroupsField, &e.ClientID, &e.ClientSecret, &e.LogoutURL, &e.ProfilePageURL, &e.ReadOnly, &e.AllowUnverifiedEmail)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, nil
}

// Update saves the provider. If it is pointed at another client or endpoint, the
// identities linked to its users are reset in the same transaction: subjects are
// only unique per issuer, and some providers (e.g. Microsoft) issue different
// ones per client, so keeping them would lock the users out.
func (r *AuthProviderStore) Update(e *AuthProvider) error {
	tx, err := GetDatabase().DB().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Lock the provider before its users, in the same order as BindAuthSubject
	if _, err := tx.Exec("SELECT 1 FROM auth_providers WHERE id = $1 FOR UPDATE", e.ID); err != nil {
		return err
	}
	if _, err := tx.Exec("UPDATE users SET auth_provider_subject = '' WHERE auth_provider_id = $1 AND EXISTS ("+
		"SELECT 1 FROM auth_providers WHERE id = $1 AND (client_id <> $2 OR auth_url <> $3 OR token_url <> $4 OR userinfo_url <> $5))",
		e.ID, e.ClientID, e.AuthURL, e.TokenURL, e.UserInfoURL); err != nil {
		return err
	}
	if _, err := tx.Exec("UPDATE auth_providers SET "+
		"organization_id = $1, "+
		"name = $2, "+
		"provider_type = $3, "+
		"auth_url = $4, "+
		"token_url = $5, "+
		"auth_style = $6, "+
		"scopes = $7, "+
		"userinfo_url = $8, "+
		"userinfo_email_field = $9, "+
		"userinfo_firstname_field = $10, "+
		"userinfo_lastname_field = $11, "+
		"userinfo_groups_field = $12, "+
		"client_id = $13, "+
		"client_secret = $14, "+
		"logout_url = $15, "+
		"profile_page_url = $16, "+
		"read_only = $17, "+
		"allow_unverified_email = $18 "+
		"WHERE id = $19",
		e.OrganizationID, e.Name, e.ProviderType, e.AuthURL, e.TokenURL, e.AuthStyle, e.Scopes, e.UserInfoURL, e.UserInfoEmailField, e.UserInfoFirstnameField, e.UserInfoLastnameField, e.UserInfoGroupsField, e.ClientID, e.ClientSecret, e.LogoutURL, e.ProfilePageURL, e.ReadOnly, e.AllowUnverifiedEmail, e.ID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *AuthProviderStore) Delete(e *AuthProvider) error {
	if err := GetAuthProviderMappingRepository().DeleteAllForProvider(e.ID); err != nil {
		return err
	}
	_, err := GetDatabase().DB().Exec("DELETE FROM auth_providers WHERE id = $1", e.ID)
	return err
}

func (r *AuthProviderStore) DeleteAll(organizationID string) error {
	_, err := GetDatabase().DB().Exec("DELETE FROM auth_providers WHERE organization_id = $1", organizationID)
	return err
}
