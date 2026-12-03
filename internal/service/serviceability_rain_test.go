package service

import (
	"context"
	"io"
	"testing"

	"github.com/qcom/qcom/internal/logging"
	"github.com/qcom/qcom/internal/models"
	"github.com/qcom/qcom/internal/timezone"
	"github.com/sirupsen/logrus"
)

type rainDarkstores struct {
	stores []models.Darkstore
}

func (f *rainDarkstores) ListAll(context.Context) ([]models.Darkstore, error) {
	return f.stores, nil
}

func (f *rainDarkstores) GetByID(_ context.Context, id string) (*models.Darkstore, error) {
	for i := range f.stores {
		if f.stores[i].DarkstoreID == id {
			return &f.stores[i], nil
		}
	}
	return nil, nil
}

type rainGeocoder struct{}

func (rainGeocoder) ReverseGeocode(context.Context, float64, float64) (string, error) {
	return "Test Road", nil
}

type rainETA struct{}

func (rainETA) GetETA(context.Context, *models.Darkstore, float64, float64) (int, error) {
	return 10, nil
}

func rainSquare() []models.PolygonPoint {
	return []models.PolygonPoint{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 2},
		{Lat: 2, Lng: 2},
		{Lat: 2, Lng: 0},
	}
}

func closedHours(t *testing.T) (string, string) {
	t.Helper()
	for start := 0; start < 23; start++ {
		ds := models.Darkstore{
			OpensAt:  sprintfHH(start),
			ClosesAt: sprintfHH(start + 1),
		}
		if ds.ValidOperatingHours() && !ds.IsOperationalAt(timezone.Now()) {
			return ds.OpensAt, ds.ClosesAt
		}
	}
	t.Fatal("could not find a closed operating-hours window")
	return "", ""
}

func sprintfHH(hour int) string {
	return string([]byte{byte('0' + hour/10), byte('0' + hour%10), ':', '0', '0'})
}

func newRainService(stores []models.Darkstore, bypass []string) *ServiceabilityService {
	logger := logrus.New()
	logger.SetOutput(io.Discard)
	svc := NewServiceabilityService(nil, nil, rainGeocoder{}, rainETA{}, logger, false, bypass)
	svc.darkstoreRepo = &rainDarkstores{stores: stores}
	return svc
}

func TestCheckServiceability_IsRaining(t *testing.T) {
	opens, closes := closedHours(t)
	inside := []float64{1, 1}
	outside := []float64{10, 10}

	cases := []struct {
		name      string
		userID    string
		bypass    []string
		lat, lng  float64
		store     models.Darkstore
		wantRain  bool
		wantServe bool
		wantETA   *int
	}{
		{
			name:     "outside zone is not raining",
			lat:      outside[0],
			lng:      outside[1],
			store:    models.Darkstore{DarkstoreID: "221", IsActive: true, IsRaining: true, OpensAt: "00:00", ClosesAt: "23:59", Polygon: rainSquare()},
			wantRain: false,
		},
		{
			name:      "inactive raining store still reports rain",
			lat:       inside[0],
			lng:       inside[1],
			store:     models.Darkstore{DarkstoreID: "221", IsActive: false, IsRaining: true, Latitude: 1, Longitude: 1, Polygon: rainSquare()},
			wantRain:  true,
			wantServe: false,
		},
		{
			name:  "inactive store without rain",
			lat:   inside[0],
			lng:   inside[1],
			store: models.Darkstore{DarkstoreID: "221", IsActive: false, Latitude: 1, Longitude: 1, Polygon: rainSquare()},
		},
		{
			name:     "closed raining store still reports rain",
			lat:      inside[0],
			lng:      inside[1],
			store:    models.Darkstore{DarkstoreID: "221", IsActive: true, IsRaining: true, OpensAt: opens, ClosesAt: closes, Latitude: 1, Longitude: 1, Polygon: rainSquare()},
			wantRain: true,
		},
		{
			name:      "serviceable raining store reports rain and keeps eta",
			lat:       inside[0],
			lng:       inside[1],
			store:     models.Darkstore{DarkstoreID: "221", IsActive: true, IsRaining: true, OpensAt: "00:00", ClosesAt: "23:59", Latitude: 1, Longitude: 1, Polygon: rainSquare()},
			wantRain:  true,
			wantServe: true,
			wantETA:   rainInt(10),
		},
		{
			name:      "serviceable store without rain",
			lat:       inside[0],
			lng:       inside[1],
			store:     models.Darkstore{DarkstoreID: "221", IsActive: true, OpensAt: "00:00", ClosesAt: "23:59", Latitude: 1, Longitude: 1, Polygon: rainSquare()},
			wantServe: true,
			wantETA:   rainInt(10),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newRainService([]models.Darkstore{tc.store}, tc.bypass)
			result, err := svc.CheckServiceability(context.Background(), tc.userID, tc.lat, tc.lng)
			if err != nil {
				t.Fatalf("CheckServiceability: %v", err)
			}
			if result.IsRaining != tc.wantRain {
				t.Fatalf("is_raining = %v, want %v", result.IsRaining, tc.wantRain)
			}
			if result.Serviceable != tc.wantServe {
				t.Fatalf("serviceable = %v, want %v", result.Serviceable, tc.wantServe)
			}
			if tc.wantETA != nil {
				if result.ETAMinutes == nil || *result.ETAMinutes != *tc.wantETA {
					t.Fatalf("eta_minutes = %v, want %d", result.ETAMinutes, *tc.wantETA)
				}
			}
		})
	}
}

func rainInt(n int) *int { return &n }

func TestAttachBypassStoreCoords_IgnoresStoreRain(t *testing.T) {
	svc := newRainService([]models.Darkstore{{
		DarkstoreID: "100",
		IsRaining:   true,
		Latitude:    1,
		Longitude:   2,
	}}, []string{"user-abc"})
	result := newBypassResult()
	op := logging.Start(context.Background(), svc.logger, "test", nil)
	svc.attachBypassStoreCoords(context.Background(), op, result)
	if result.IsRaining {
		t.Fatal("bypass result must stay not raining even when store 100 has rain on")
	}
	if result.Latitude != 1 || result.Longitude != 2 {
		t.Fatalf("bypass coords = %v,%v, want 1,2", result.Latitude, result.Longitude)
	}
}

func TestAttachStore_DoesNotCopyRainOntoBypass(t *testing.T) {
	result := newBypassResult()
	attachStore(result, &models.Darkstore{
		DarkstoreID: "100",
		Latitude:    1,
		Longitude:   2,
		IsRaining:   true,
	})
	if result.IsRaining {
		t.Fatal("attachStore must not copy rain onto the bypass result")
	}
}
