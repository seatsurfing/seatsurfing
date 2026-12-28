package test

import (
	"encoding/json"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
	. "github.com/seatsurfing/seatsurfing/server/testutil"
)

func TestAuthStateRepositoryClaimActiveSimple(t *testing.T) {
	ClearTestDB()
	authState := &AuthState{
		Expiry:        time.Now().Add(30 * time.Minute),
		AuthStateType: AuthPublicBooking,
		Payload:       `{"foo":"bar"}`,
		Key:           "jane.doe@test.com",
	}
	if err := GetAuthStateRepository().Create(authState); err != nil {
		t.Fatal(err)
	}

	claimed, err := GetAuthStateRepository().ClaimActive(authState.ID, AuthPublicBooking)
	CheckTestBool(t, true, err == nil)
	CheckTestString(t, `{"foo":"bar"}`, claimed.Payload)

	// Second claim must fail: the row was deleted by the first claim.
	_, err = GetAuthStateRepository().ClaimActive(authState.ID, AuthPublicBooking)
	CheckTestBool(t, true, err != nil)

	// The state is also gone for a plain lookup.
	_, err = GetAuthStateRepository().GetOne(authState.ID)
	CheckTestBool(t, true, err != nil)
}

func TestAuthStateRepositoryClaimActiveWrongType(t *testing.T) {
	ClearTestDB()
	authState := &AuthState{
		Expiry:        time.Now().Add(30 * time.Minute),
		AuthStateType: AuthTotpSetup,
		Payload:       `{"foo":"bar"}`,
		Key:           "jane.doe@test.com",
	}
	if err := GetAuthStateRepository().Create(authState); err != nil {
		t.Fatal(err)
	}

	// Claiming with a mismatched type must fail and must not delete the row,
	// so an ID from an unrelated flow (e.g. TOTP setup) cannot be invalidated
	// by posting it to an endpoint that claims a different type (e.g. public
	// booking confirmation).
	_, err := GetAuthStateRepository().ClaimActive(authState.ID, AuthPublicBooking)
	CheckTestBool(t, true, err != nil)

	stillThere, err := GetAuthStateRepository().GetOne(authState.ID)
	CheckTestBool(t, true, err == nil)
	CheckTestString(t, `{"foo":"bar"}`, stillThere.Payload)
}

func TestAuthStateRepositoryClaimActiveExpired(t *testing.T) {
	ClearTestDB()
	authState := &AuthState{
		Expiry:        time.Now().Add(-1 * time.Minute),
		AuthStateType: AuthPublicBooking,
		Payload:       `{"foo":"bar"}`,
		Key:           "jane.doe@test.com",
	}
	if err := GetAuthStateRepository().Create(authState); err != nil {
		t.Fatal(err)
	}

	_, err := GetAuthStateRepository().ClaimActive(authState.ID, AuthPublicBooking)
	CheckTestBool(t, true, err != nil)
}

// TestAuthStateRepositoryClaimActiveConcurrent guards against the double-opt-in
// public booking regression where GetOneActive (a plain SELECT) followed by a
// deferred Delete let two concurrent confirmations of the same one-time link
// both observe the state as active and each create a booking. ClaimActive
// folds the read and the invalidation into a single atomic DELETE ... RETURNING,
// so Postgres serializes concurrent claims on the same row and only one caller
// ever gets the payload back.
func TestAuthStateRepositoryClaimActiveConcurrent(t *testing.T) {
	ClearTestDB()
	payload, err := json.Marshal(map[string]string{"foo": "bar"})
	if err != nil {
		t.Fatal(err)
	}
	authState := &AuthState{
		Expiry:        time.Now().Add(30 * time.Minute),
		AuthStateType: AuthPublicBooking,
		Payload:       string(payload),
		Key:           "jane.doe@test.com",
	}
	if err := GetAuthStateRepository().Create(authState); err != nil {
		t.Fatal(err)
	}

	numAttempts := 20
	var successCount int32
	var wg sync.WaitGroup
	wg.Add(numAttempts)
	for i := 0; i < numAttempts; i++ {
		go func() {
			defer wg.Done()
			if _, err := GetAuthStateRepository().ClaimActive(authState.ID, AuthPublicBooking); err == nil {
				atomic.AddInt32(&successCount, 1)
			}
		}()
	}
	wg.Wait()

	CheckTestInt(t, 1, int(successCount))
}

func TestAuthStateRepositoryClaimActiveForKeyConcurrent(t *testing.T) {
	ClearTestDB()
	state := &AuthState{
		Expiry:        time.Now().Add(5 * time.Minute),
		AuthStateType: AuthRequestState,
		Payload:       `{"type":"ui"}`,
		Key:           "provider",
	}
	if err := GetAuthStateRepository().Create(state); err != nil {
		t.Fatal(err)
	}
	var successes atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			claimed, err := GetAuthStateRepository().ClaimActiveForKey(state.ID, AuthRequestState, state.Key)
			if err == nil {
				successes.Add(1)
				CheckTestString(t, state.Payload, claimed.Payload)
				CheckTestString(t, state.Key, claimed.Key)
			}
		})
	}
	wg.Wait()
	CheckTestInt(t, 1, int(successes.Load()))
}

func TestAuthStateRepositoryDeleteByPayloadAndType(t *testing.T) {
	ClearTestDB()
	mk := func(payload string, typ AuthStateType) *AuthState {
		e := &AuthState{Expiry: time.Now().Add(time.Hour), AuthStateType: typ, Payload: payload}
		if err := GetAuthStateRepository().Create(e); err != nil {
			t.Fatal(err)
		}
		return e
	}
	a1 := mk("user-a", AuthInviteUser)
	a2 := mk("user-a", AuthInviteUser)
	aReset := mk("user-a", AuthResetPasswordRequest)
	b1 := mk("user-b", AuthInviteUser)

	if err := GetAuthStateRepository().DeleteByPayloadAndType("user-a", AuthInviteUser); err != nil {
		t.Fatal(err)
	}
	for _, e := range []*AuthState{a1, a2} {
		if _, err := GetAuthStateRepository().GetOne(e.ID); err == nil {
			t.Fatal("expected invitation state to be deleted")
		}
	}
	for _, e := range []*AuthState{aReset, b1} {
		if _, err := GetAuthStateRepository().GetOne(e.ID); err != nil {
			t.Fatal("unrelated state must be kept")
		}
	}
}

func TestAuthStateRepositoryIncrementAttempts(t *testing.T) {
	ClearTestDB()
	authState := &AuthState{
		Expiry:        time.Now().Add(30 * time.Minute),
		AuthStateType: AuthDeleteOrg,
		Payload:       `{"organizationId":"org-1","code":"123456"}`,
	}
	if err := GetAuthStateRepository().Create(authState); err != nil {
		t.Fatal(err)
	}

	// The counter starts absent and counts up from zero.
	for expected := 1; expected <= 3; expected++ {
		attempts, err := GetAuthStateRepository().IncrementAttempts(authState.ID)
		CheckTestIsNil(t, err)
		CheckTestInt(t, expected, attempts)
	}

	// The rest of the payload is preserved.
	stored, err := GetAuthStateRepository().GetOne(authState.ID)
	CheckTestIsNil(t, err)
	var decoded map[string]any
	CheckTestIsNil(t, json.Unmarshal([]byte(stored.Payload), &decoded))
	CheckTestString(t, "org-1", decoded["organizationId"].(string))
	CheckTestString(t, "123456", decoded["code"].(string))

	// Unknown states report an error.
	if _, err := GetAuthStateRepository().IncrementAttempts("00000000-0000-0000-0000-000000000099"); err == nil {
		t.Fatal("expected an error for an unknown state")
	}
}

func TestAuthStateRepositoryIncrementAttemptsConcurrent(t *testing.T) {
	ClearTestDB()
	authState := &AuthState{
		Expiry:        time.Now().Add(30 * time.Minute),
		AuthStateType: AuthDeleteOrg,
		Payload:       `{"organizationId":"org-1","code":"123456"}`,
	}
	if err := GetAuthStateRepository().Create(authState); err != nil {
		t.Fatal(err)
	}

	// Concurrent increments must not lose counts: the single UPDATE statement
	// serializes on the row lock.
	numAttempts := 20
	var wg sync.WaitGroup
	wg.Add(numAttempts)
	for i := 0; i < numAttempts; i++ {
		go func() {
			defer wg.Done()
			if _, err := GetAuthStateRepository().IncrementAttempts(authState.ID); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	stored, err := GetAuthStateRepository().GetOne(authState.ID)
	CheckTestIsNil(t, err)
	var decoded struct {
		Attempts int `json:"attempts"`
	}
	CheckTestIsNil(t, json.Unmarshal([]byte(stored.Payload), &decoded))
	CheckTestInt(t, numAttempts, decoded.Attempts)
}
