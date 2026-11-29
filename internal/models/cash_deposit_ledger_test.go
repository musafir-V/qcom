package models

import "testing"

func TestCashDepositLedgerKeys(t *testing.T) {
	e := &CashDepositLedger{
		DEID:      "+260971234567",
		DepositID: "dep-789",
	}
	if got, want := e.GetPK(), "CASHDEP!+260971234567"; got != want {
		t.Errorf("GetPK() = %q, want %q", got, want)
	}
	if got, want := e.GetSK(), "dep-789"; got != want {
		t.Errorf("GetSK() = %q, want %q", got, want)
	}
}

func TestSumDepositedOnDate(t *testing.T) {
	entries := []*CashDepositLedger{
		// 22:30 UTC 9 Jun is 00:30 10 Jun in Zambia (UTC+2) — counts for the 10th.
		{AppliedAmountZMW: 100, CreatedAt: "2026-06-09T22:30:00Z"},
		// 20:00 UTC 9 Jun is 22:00 9 Jun in Zambia — previous day.
		{AppliedAmountZMW: 40, CreatedAt: "2026-06-09T20:00:00Z"},
		{AppliedAmountZMW: 25.5, CreatedAt: "2026-06-10T08:00:00Z"},
		{AppliedAmountZMW: 10, CreatedAt: "not-a-time"},
		nil,
	}

	if got := SumDepositedOnDate(entries, "2026-06-10"); got != 125.5 {
		t.Fatalf("10 Jun: got %v, want 125.5", got)
	}
	if got := SumDepositedOnDate(entries, "2026-06-09"); got != 40 {
		t.Fatalf("9 Jun: got %v, want 40", got)
	}
	if got := SumDepositedOnDate(nil, "2026-06-10"); got != 0 {
		t.Fatalf("nil ledger: got %v, want 0", got)
	}
}
