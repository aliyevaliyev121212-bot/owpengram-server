package adminapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"telesrv/internal/admin"
)

type roleCaptureService struct {
	Service
	frozenActor string
	starsActor  string
	frozenCalls int
	starsCalls  int
}

func (s *roleCaptureService) SetAccountFrozen(_ context.Context, req admin.SetAccountFrozenRequest) (admin.CommandResult, error) {
	s.frozenCalls++
	s.frozenActor = req.Actor
	return admin.CommandResult{CommandID: req.CommandID, Message: "ok"}, nil
}

func (s *roleCaptureService) GrantStars(_ context.Context, req admin.GrantStarsRequest) (admin.CommandResult, error) {
	s.starsCalls++
	s.starsActor = req.Actor
	return admin.CommandResult{CommandID: req.CommandID, Message: "ok"}, nil
}

func newRoleServer(svc Service, permissions ...string) *Server {
	return &Server{
		token:  "owner-master",
		scoped: []ScopedToken{{Name: "admin-ops", Token: "admin-token", Permissions: permissions}},
		svc:    svc,
	}
}

func doJSON(t *testing.T, srv *Server, token, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)
	return rec
}

func TestRoleAdminPermissionSet(t *testing.T) {
	admin := newPermissionSet([]string{RoleAdmin})
	for _, want := range []string{PermissionAccountsFreeze, PermissionStarsGrant, PermissionStarGiftsIssue, PermissionStarGiftsCatalogRead} {
		if !admin.Has(want) {
			t.Errorf("role.admin must carry %s", want)
		}
	}
	for _, denied := range []string{PermissionAccountsUnfreeze, PermissionStarGiftsCatalogManage, PermissionStarGiftsBatchIssue, PermissionPremiumManage, PermissionBotTokenRead, "stars.grant.batch", "admins.manage"} {
		if admin.Has(denied) {
			t.Errorf("role.admin must NOT carry %s", denied)
		}
	}
	if admin.all {
		t.Fatal("role.admin must not be a wildcard")
	}
}

func TestRoleOwnerIsWildcard(t *testing.T) {
	owner := newPermissionSet([]string{RoleOwner})
	if !owner.all || !owner.Has("anything.at.all") {
		t.Fatal("role.owner must carry every permission")
	}
}

func TestAdminTokenWithoutCredentialsIsRejected(t *testing.T) {
	svc := &roleCaptureService{}
	srv := newRoleServer(svc, RoleAdmin)
	rec := doJSON(t, srv, "", "/v1/accounts/grant-stars", `{"command_id":"c","reason":"r","user_id":1,"amount":5}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token: got %d, want 401", rec.Code)
	}
	rec = doJSON(t, srv, "wrong", "/v1/accounts/grant-stars", `{"command_id":"c","reason":"r","user_id":1,"amount":5}`)
	if rec.Code != http.StatusUnauthorized || svc.starsCalls != 0 {
		t.Fatalf("bad token: got %d calls=%d, want 401/0", rec.Code, svc.starsCalls)
	}
}

func TestAdminCanFreezeButNotUnfreezeByDefault(t *testing.T) {
	svc := &roleCaptureService{}
	srv := newRoleServer(svc, RoleAdmin)

	rec := doJSON(t, srv, "admin-token", "/v1/accounts/set-frozen", `{"command_id":"f1","reason":"spam","user_id":7,"frozen":true,"actor":"spoofed-owner"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("freeze: got %d %s, want 200", rec.Code, rec.Body.String())
	}
	if svc.frozenActor != "admin-ops" {
		t.Fatalf("actor must come from the token, got %q", svc.frozenActor)
	}

	rec = doJSON(t, srv, "admin-token", "/v1/accounts/set-frozen", `{"command_id":"f2","reason":"mistake","user_id":7,"frozen":false}`)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), PermissionAccountsUnfreeze) {
		t.Fatalf("unfreeze without permission: got %d %s, want 403 naming %s", rec.Code, rec.Body.String(), PermissionAccountsUnfreeze)
	}
	if svc.frozenCalls != 1 {
		t.Fatalf("unfreeze must not reach the service, calls=%d", svc.frozenCalls)
	}
}

func TestOwnerGrantedUnfreezeAllowsAdminToUnban(t *testing.T) {
	svc := &roleCaptureService{}
	srv := newRoleServer(svc, RoleAdmin, PermissionAccountsUnfreeze)
	rec := doJSON(t, srv, "admin-token", "/v1/accounts/set-frozen", `{"command_id":"f3","reason":"appeal","user_id":7,"frozen":false}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("unfreeze with permission: got %d %s, want 200", rec.Code, rec.Body.String())
	}
}

func TestAdminGrantsStarsToOneUserAndActorIsFromToken(t *testing.T) {
	svc := &roleCaptureService{}
	srv := newRoleServer(svc, RoleAdmin)
	rec := doJSON(t, srv, "admin-token", "/v1/accounts/grant-stars", `{"command_id":"s1","reason":"promo","user_id":9,"amount":50,"actor":"spoofed-owner"}`)
	if rec.Code != http.StatusOK || svc.starsCalls != 1 {
		t.Fatalf("grant: got %d calls=%d, want 200/1", rec.Code, svc.starsCalls)
	}
	if svc.starsActor != "admin-ops" {
		t.Fatalf("actor must come from the token, got %q", svc.starsActor)
	}
}

func TestAdminCannotReachOwnerOnlyRoutes(t *testing.T) {
	svc := &roleCaptureService{}
	srv := newRoleServer(svc, RoleAdmin)
	for _, path := range []string{
		"/v1/accounts/grant-premium",
		"/v1/accounts/set-verified",
		"/v1/accounts/set-profile",
		"/v1/accounts/revoke-sessions",
		"/v1/star-gift-catalog/create",
		"/v1/star-gift-catalog/publish-collectibles",
		"/v1/broadcasts/create",
		"/v1/bots/export-token",
		"/v1/system-notice",
	} {
		rec := doJSON(t, srv, "admin-token", path, `{}`)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s: admin got %d, want 403", path, rec.Code)
		}
	}
}

func TestMasterTokenStillReachesEverything(t *testing.T) {
	svc := &roleCaptureService{}
	srv := newRoleServer(svc, RoleAdmin)
	rec := doJSON(t, srv, "owner-master", "/v1/accounts/set-frozen", `{"command_id":"m1","reason":"owner","actor":"owner","user_id":7,"frozen":false}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("master unfreeze: got %d %s, want 200", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, srv, "owner-master", "/v1/accounts/grant-stars", `{"command_id":"m2","reason":"owner","actor":"owner","user_id":7,"amount":1}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("master grant: got %d %s, want 200", rec.Code, rec.Body.String())
	}
}
