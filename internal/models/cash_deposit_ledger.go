package models

import (
	"time"

	"github.com/qcom/qcom/internal/money"
	"github.com/qcom/qcom/internal/timezone"
)

// CashDepositLedger is one cash-deposit event for a DE, recorded when a driver
// deposits collected COD cash back at a hub. Stored in its own partition
// (PK=CASHDEP!{phone}) so it never appears in earnings queries (which key on
// EARN!{deId}). DEID is the rider phone, not the prefixed DE203… id. SK is the
// deposit_id for idempotent retries.
type CashDepositLedger struct {
	DEID               string  `json:"de_id" dynamodbav:"de_id"`
	DepositID          string  `json:"deposit_id" dynamodbav:"deposit_id"`
	RequestedAmountZMW float64 `json:"requested_amount_zmw" dynamodbav:"requested_amount_zmw"`
	AppliedAmountZMW   float64 `json:"applied_amount_zmw" dynamodbav:"applied_amount_zmw"`
	CreatedAt          string  `json:"created_at" dynamodbav:"created_at"`
}

func (e *CashDepositLedger) GetPK() string { return "CASHDEP!" + e.DEID }
func (e *CashDepositLedger) GetSK() string { return e.DepositID }

// SumDepositedOnDate totals applied COD deposits whose created_at falls on
// today in Zambia ("2006-01-02"). Unparseable timestamps are skipped. The
// applied amount is what left the driver's hand, not the requested amount.
func SumDepositedOnDate(entries []*CashDepositLedger, today string) float64 {
	var sum float64
	for _, e := range entries {
		if e == nil || e.CreatedAt == "" {
			continue
		}
		created, err := time.Parse(time.RFC3339, e.CreatedAt)
		if err != nil {
			continue
		}
		if created.In(timezone.ZambiaLocation()).Format("2006-01-02") != today {
			continue
		}
		sum += e.AppliedAmountZMW
	}
	return money.Round2ZMW(sum)
}
