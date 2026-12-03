package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/qcom/qcom/internal/models"
	"github.com/qcom/qcom/internal/repository"
	"github.com/sirupsen/logrus"
)

type rainUpdateStore struct {
	fakeDarkstoreStore
	current *models.Darkstore
	got     repository.UpdateDarkstoreInput
}

func (f *rainUpdateStore) GetByID(context.Context, string) (*models.Darkstore, error) {
	return f.current, nil
}

func (f *rainUpdateStore) Update(_ context.Context, _ string, in repository.UpdateDarkstoreInput) (*models.Darkstore, error) {
	f.got = in
	updated := *f.current
	if in.IsRaining != nil {
		updated.IsRaining = *in.IsRaining
	}
	return &updated, nil
}

func TestUpdateDarkstore_IsRainingOnly(t *testing.T) {
	logger := logrus.New()
	logger.SetOutput(io.Discard)
	store := &rainUpdateStore{current: &models.Darkstore{
		DarkstoreID: "221",
		Name:        "Kabulonga",
		IsActive:    true,
		IsRaining:   false,
		OpensAt:     "08:00",
		ClosesAt:    "22:00",
	}}
	h := &AdminStoreHandlers{darkstoreRepo: store, logger: logger}

	body := bytes.NewBufferString(`{"is_raining":true}`)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/admin/darkstores/221", body)
	req = mux.SetURLVars(req, map[string]string{"id": "221"})
	rec := httptest.NewRecorder()
	h.UpdateDarkstore(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if store.got.IsRaining == nil || !*store.got.IsRaining {
		t.Fatalf("update is_raining = %v, want true", store.got.IsRaining)
	}
	if store.got.Name != nil || store.got.Latitude != nil || store.got.Polygon != nil {
		t.Fatalf("rain update must not touch other fields: %+v", store.got)
	}

	var dto map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
		t.Fatalf("decode: %v", err)
	}
	raining, ok := dto["is_raining"].(bool)
	if !ok || !raining {
		t.Fatalf("response is_raining = %v, want true", dto["is_raining"])
	}
}

func TestUpdateDarkstore_TurnRainOffOnActiveStore(t *testing.T) {
	logger := logrus.New()
	logger.SetOutput(io.Discard)
	store := &rainUpdateStore{current: &models.Darkstore{
		DarkstoreID: "221",
		Name:        "Kabulonga",
		IsActive:    true,
		IsRaining:   true,
	}}
	h := &AdminStoreHandlers{darkstoreRepo: store, logger: logger}

	body := bytes.NewBufferString(`{"is_raining":false}`)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/admin/darkstores/221", body)
	req = mux.SetURLVars(req, map[string]string{"id": "221"})
	rec := httptest.NewRecorder()
	h.UpdateDarkstore(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if store.got.IsRaining == nil || *store.got.IsRaining {
		t.Fatalf("update is_raining = %v, want false", store.got.IsRaining)
	}
}
