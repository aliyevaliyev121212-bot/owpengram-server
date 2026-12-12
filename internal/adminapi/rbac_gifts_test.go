package adminapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"telesrv/internal/admin"
)

type captureGiftGrantService struct {
	Service
	request admin.GiveStarGiftRequest
}

func (s *captureGiftGrantService) GiveStarGift(_ context.Context, req admin.GiveStarGiftRequest) (admin.CommandResult, error) {
	s.request = req
	return admin.CommandResult{Message: "captured"}, nil
}


func TestStarGiftScopedPermissionsAreSeparated(t *testing.T) {
	tests := []struct {
		name        string
		permissions []string
		required    string
		wantStatus  int
	}{
		{name: "catalog read cannot manage", permissions: []string{PermissionStarGiftsCatalogRead}, required: PermissionStarGiftsCatalogManage, wantStatus: http.StatusForbidden},
		{name: "catalog manage does not imply issue", permissions: []string{PermissionStarGiftsCatalogManage}, required: PermissionStarGiftsIssue, wantStatus: http.StatusForbidden},
		{name: "issue permission is accepted", permissions: []string{PermissionStarGiftsIssue}, required: PermissionStarGiftsIssue, wantStatus: http.StatusNoContent},
		{name: "catalog read is accepted", permissions: []string{PermissionStarGiftsCatalogRead}, required: PermissionStarGiftsCatalogRead, wantStatus: http.StatusNoContent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			srv := &Server{
				token: "master",
				scoped: []ScopedToken{{Name: "gift-operator", Token: "scoped", Permissions: tt.permissions}},
			}
			handler := srv.authorized(tt.required, func(w http.ResponseWriter, _ *http.Request) {
				called = true
				w.WriteHeader(http.StatusNoContent)
			})
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			req.Header.Set("Authorization", "Bearer scoped")
			rec := httptest.NewRecorder()
			handler(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status=%d body=%s, want %d", rec.Code, rec.Body.String(), tt.wantStatus)
			}
			if called != (tt.wantStatus == http.StatusNoContent) {
				t.Fatalf("handler called=%v for status %d", called, rec.Code)
			}
		})
	}
}

func TestStarGiftMasterTokenRetainsAllPermissions(t *testing.T) {
	srv := &Server{token: "master"}
	called := false
	handler := srv.authorized(PermissionStarGiftsIssue, func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.Header.Set("Authorization", "Bearer master")
	rec := httptest.NewRecorder()
	handler(rec, req)
	if rec.Code != http.StatusNoContent || !called {
		t.Fatalf("status=%d called=%v body=%s", rec.Code, called, rec.Body.String())
	}
}

func TestStarGiftRoutesRejectScopedTokenWithoutRequiredPermission(t *testing.T) {
	srv := &Server{
		token: "master",
		scoped: []ScopedToken{{
			Name: "catalog-reader", Token: "reader",
			Permissions: []string{PermissionStarGiftsCatalogRead},
		}},
	}
	tests := []struct {
		method string
		path   string
	}{
		{method: http.MethodPost, path: "/v1/star-gift-catalog/give"},
		{method: http.MethodPost, path: "/v1/star-gift-catalog/create"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			req.Header.Set("Authorization", "Bearer reader")
			rec := httptest.NewRecorder()
			srv.routes().ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("status=%d body=%s, want 403", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestStarGiftBatchPermissionIsSeparateFromSingleGiftIssue(t *testing.T) {
	srv := &Server{
		token: "master",
		scoped: []ScopedToken{
			{Name: "single-issuer", Token: "single", Permissions: []string{PermissionStarGiftsIssue}},
			{Name: "batch-issuer", Token: "batch", Permissions: []string{PermissionStarGiftsBatchIssue}},
		},
	}
	for _, tt := range []struct {
		name string
		token string
		required string
		want int
	}{
		{name: "single issue cannot run batch", token: "single", required: PermissionStarGiftsBatchIssue, want: http.StatusForbidden},
		{name: "batch issue cannot read history unless granted", token: "batch", required: PermissionStarGiftsBatchRead, want: http.StatusForbidden},
		{name: "batch issue is accepted", token: "batch", required: PermissionStarGiftsBatchIssue, want: http.StatusNoContent},
	} {
		t.Run(tt.name, func(t *testing.T) {
			handler := srv.authorized(tt.required, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			req.Header.Set("Authorization", "Bearer "+tt.token)
			rec := httptest.NewRecorder()
			handler(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status=%d body=%s, want %d", rec.Code, rec.Body.String(), tt.want)
			}
		})
	}
}

func TestScopedGiftIssuerCannotSpoofAuditActor(t *testing.T) {
	capture := &captureGiftGrantService{}
	srv := &Server{
		token: "master",
		scoped: []ScopedToken{{
			Name: "veyra-super-admin", Token: "gift-token",
			Permissions: []string{PermissionStarGiftsIssue},
		}},
		svc: capture,
	}
	body := strings.NewReader(`{"command_id":"gift-1","actor":"forged-admin","reason":"test grant","gift_id":"9000000000000001","user_id":"42","upgrade":true}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/star-gift-catalog/give", body)
	req.Header.Set("Authorization", "Bearer gift-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if capture.request.Actor != "veyra-super-admin" {
		t.Fatalf("actor=%q, want scoped token identity", capture.request.Actor)
	}
}
