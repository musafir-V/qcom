package models

import (
	"strings"
)

// UnassignedStoreSentinel is the assigned_store_index_key value for a DE that
// has no permanent home darkstore yet. Keeping a sentinel (rather than an empty
// key) keeps every DE present in the AssignedStoreIndex GSI so admins can query
// the "Unassigned" bucket to find and assign them.
const UnassignedStoreSentinel = "UNASSIGNED"

type DEStatus string

const (
	DEStatusOffline  DEStatus = "offline"
	DEStatusEligible DEStatus = "eligible"
	DEStatusBusy     DEStatus = "busy"
	DEStatusFree     DEStatus = "free"
)

// DutyIndexKeyOnDuty builds the DEDutyIndex partition value for an on-duty DE at
// a store. It is set while the DE is eligible or free and cleared for busy/offline.
func DutyIndexKeyOnDuty(storeID string) string {
	return "DE_ONDUTY#" + storeID
}

// AssignedStoreIndexKeyFor builds the AssignedStoreIndex partition value for a
// DE's permanent home darkstore: the raw store ID when assigned, or the
// UNASSIGNED sentinel when the DE has no assigned store yet. This keeps the GSI
// non-sparse so the "Unassigned" bucket is queryable.
func AssignedStoreIndexKeyFor(assignedStoreID string) string {
	if strings.TrimSpace(assignedStoreID) == "" {
		return UnassignedStoreSentinel
	}
	return assignedStoreID
}

// NameLower normalizes a name for the AssignedStoreIndex sort key, giving
// case-insensitive ordering and begins_with prefix search.
func NameLower(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// IsOnline reports whether a status counts as online for presence accounting:
// eligible, busy, and free are all online; only offline is not.
func (s DEStatus) IsOnline() bool {
	return s == DEStatusEligible || s == DEStatusBusy || s == DEStatusFree
}

type DeliveryExecutive struct {
	DEID              string   `json:"de_id" dynamodbav:"de_id"`
	PhoneNumber       string   `json:"phone_number" dynamodbav:"phone_number"`
	Name              string   `json:"name" dynamodbav:"name"`
	ProfileURL        string   `json:"profile_url" dynamodbav:"profile_url"`
	NRCURL            string   `json:"nrc_url" dynamodbav:"nrc_url"`
	DriverLicenseURL  string   `json:"driver_license_url" dynamodbav:"driver_license_url"`
	NRCNumber         string   `json:"nrc_number" dynamodbav:"nrc_number"`
	AirtelMoneyNumber string   `json:"airtel_money_number" dynamodbav:"airtel_money_number"`
	BikeNumber        string   `json:"bike_number" dynamodbav:"bike_number"`
	BikeBrand         string   `json:"bike_brand" dynamodbav:"bike_brand"`
	Status            DEStatus `json:"status" dynamodbav:"status"`
	// AssignedStoreID is the DE's permanent "home" darkstore, set by an admin at
	// onboarding (and editable later). Unlike CurrentStoreID (ephemeral live-duty
	// location) this persists across duty sessions. A DE may only start duty by
	// scanning the QR of this store. Empty means unassigned.
	AssignedStoreID string `json:"assigned_store_id,omitempty" dynamodbav:"assigned_store_id,omitempty"`
	// AssignedStoreIndexKey is the AssignedStoreIndex GSI hash key: the assigned
	// store ID, or the UNASSIGNED sentinel when no store is assigned. Always kept
	// in sync with AssignedStoreID so every DE is queryable by store (or the
	// Unassigned bucket).
	AssignedStoreIndexKey string `json:"assigned_store_index_key,omitempty" dynamodbav:"assigned_store_index_key,omitempty"`
	// NameLower is the lowercased Name, used as the AssignedStoreIndex sort key
	// for case-insensitive name ordering and begins_with prefix search.
	NameLower string `json:"name_lower,omitempty" dynamodbav:"name_lower,omitempty"`
	// Set to "DE_ONDUTY#{storeId}" while the DE is eligible OR free (on-duty),
	// cleared for busy/offline. Used by the DEDutyIndex GSI so the assignment
	// cron (filter status=eligible) and on-duty metrics can query by store.
	DutyIndexKey string `json:"duty_index_key,omitempty" dynamodbav:"duty_index_key,omitempty"`
	// ScanDeadlineAt is leftover from the removed 15-minute sweep. Writes now
	// REMOVE it; the field remains so old items still unmarshal.
	ScanDeadlineAt string `json:"scan_deadline_at,omitempty" dynamodbav:"scan_deadline_at,omitempty"`
	// LastScan* stamp the most recent validated presence scan. Cron assignment
	// requires LastScanAt >= today's store opens_at.
	LastScanLat    float64 `json:"last_scan_lat,omitempty" dynamodbav:"last_scan_lat,omitempty"`
	LastScanLng    float64 `json:"last_scan_lng,omitempty" dynamodbav:"last_scan_lng,omitempty"`
	LastScanAt     string  `json:"last_scan_at,omitempty" dynamodbav:"last_scan_at,omitempty"`
	CurrentStoreID string  `json:"current_store_id,omitempty" dynamodbav:"current_store_id,omitempty"`
	CurrentOrderID string  `json:"current_order_id,omitempty" dynamodbav:"current_order_id,omitempty"`
	CurrentTripID  string  `json:"current_trip_id,omitempty" dynamodbav:"current_trip_id,omitempty"`
	// LastTripID is the trip this rider most recently completed, held until
	// their next store scan so that scan can be stamped as the trip's return.
	LastTripID string `json:"last_trip_id,omitempty" dynamodbav:"last_trip_id,omitempty"`
	// LastAppVersion is the DE app semver last seen on an authenticated request
	// (header X-App-Version). Empty means an old app; merge is refused.
	LastAppVersion string `json:"last_app_version,omitempty" dynamodbav:"last_app_version,omitempty"`
	// ShiftStartTime is the earliest saved arrival, "HH:MM" in Zambia local time.
	ShiftStartTime string `json:"shift_start_time,omitempty" dynamodbav:"shift_start_time,omitempty"`
	// ShiftStartSetAt is when that earliest start was saved (RFC3339).
	ShiftStartSetAt string `json:"shift_start_set_at,omitempty" dynamodbav:"shift_start_set_at,omitempty"`
	// OpenPunctualityMinutes is the signed sum since the last clear.
	// Positive is early, negative is late.
	OpenPunctualityMinutes int `json:"open_punctuality_minutes" dynamodbav:"open_punctuality_minutes"`
	// LastScoredDate is the Zambia date of the latest scored day ("2006-01-02").
	LastScoredDate string `json:"last_scored_date,omitempty" dynamodbav:"last_scored_date,omitempty"`
	// LastScoredMinutes is that day's signed minutes. Zero is a real on-time score.
	LastScoredMinutes   int    `json:"last_scored_minutes" dynamodbav:"last_scored_minutes"`
	TotalTripsCompleted int    `json:"total_trips_completed" dynamodbav:"total_trips_completed"`
	DailyTripCount      int    `json:"daily_trip_count" dynamodbav:"daily_trip_count"`
	DailyCountDate      string `json:"daily_count_date,omitempty" dynamodbav:"daily_count_date,omitempty"`
	// DailyOrderCount is completed drops today. DailyOrderCountDate is the Zambia
	// date that count belongs to. A separate date from DailyCountDate so a drop
	// and a trip completion cannot reset each other's counter.
	DailyOrderCount     int     `json:"daily_order_count" dynamodbav:"daily_order_count"`
	DailyOrderCountDate string  `json:"daily_order_count_date,omitempty" dynamodbav:"daily_order_count_date,omitempty"`
	InHandCashZMW       float64 `json:"in_hand_cash_zmw" dynamodbav:"in_hand_cash_zmw"`
	LastDisbursedAt     string  `json:"last_disbursed_at,omitempty" dynamodbav:"last_disbursed_at,omitempty"`
	ReferralCode        string  `json:"referral_code,omitempty" dynamodbav:"referral_code,omitempty"`
	// Archived is a soft-delete flag. Old items missing the attribute unmarshal
	// as false. Not a duty status — archived DEs stay offline.
	Archived   bool   `json:"archived" dynamodbav:"archived"`
	ArchivedAt string `json:"archived_at,omitempty" dynamodbav:"archived_at,omitempty"`
	CreatedAt  string `json:"created_at" dynamodbav:"created_at"`
	UpdatedAt  string `json:"updated_at" dynamodbav:"updated_at"`
}

func (de *DeliveryExecutive) GetPK() string {
	return "DE!" + de.PhoneNumber
}

func (de *DeliveryExecutive) GetSK() string {
	return "METADATA"
}

// TripsToday returns the DE's completed trip count for `today` (Zambia date,
// "2006-01-02"). DailyTripCount only resets when a trip completes on a new day,
// so a stale DailyCountDate means zero trips have happened today.
func (de *DeliveryExecutive) TripsToday(today string) int {
	if de.DailyCountDate != today {
		return 0
	}
	return de.DailyTripCount
}

// OrdersToday returns completed drops for `today` (Zambia date, "2006-01-02").
// DailyOrderCount only resets when a drop completes on a new day, so a stale
// DailyOrderCountDate means no orders have been delivered today.
func (de *DeliveryExecutive) OrdersToday(today string) int {
	if de == nil || de.DailyOrderCountDate != today {
		return 0
	}
	return de.DailyOrderCount
}

// CashExceeds reports whether the DE's in-hand COD cash is strictly above the
// given limit. At exactly the limit the DE is still eligible.
func (de *DeliveryExecutive) CashExceeds(limit float64) bool {
	return de.InHandCashZMW > limit
}
