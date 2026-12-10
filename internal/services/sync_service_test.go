package services

import (
	"encoding/json"
	"testing"

	"finsense-api/internal/models"
)

func TestNormalizeEntityDataConvertsSwiftArrayMonthlyOverrides(t *testing.T) {
	raw := map[string]interface{}{
		"id":                       "11111111-1111-1111-1111-111111111111",
		"seriesId":                 "22222222-2222-2222-2222-222222222222",
		"name":                     "Galao de Agua",
		"year":                     float64(2026),
		"month":                    float64(12),
		"plannedQuantity":          float64(4),
		"estimatedUnitPrice":       float64(25.0),
		"repeatForFutureMonths":    true,
		"monthlyOverrides": []interface{}{
			float64(202612),
			map[string]interface{}{
				"name":               "Galao Premium",
				"plannedQuantity":    float64(6),
				"estimatedUnitPrice": float64(30.0),
			},
		},
	}

	normalized := normalizeEntityData(raw)
	jsonBytes, err := json.Marshal(normalized)
	if err != nil {
		t.Fatalf("failed to marshal normalized payload: %v", err)
	}

	var rule models.CategoryQuotaRule
	if err := json.Unmarshal(jsonBytes, &rule); err != nil {
		t.Fatalf("expected CategoryQuotaRule to unmarshal after array normalization, got error: %v", err)
	}

	if len(rule.MonthlyOverrides) != 1 {
		t.Fatalf("expected 1 monthly override entry, got %d", len(rule.MonthlyOverrides))
	}
	if _, ok := rule.MonthlyOverrides["202612"]; !ok {
		t.Fatalf("expected key 202612 in monthly_overrides, got keys: %#v", rule.MonthlyOverrides)
	}
}

func TestNormalizeEntityDataPreservesObjectMonthlyOverridesAndLinkedQuotaFields(t *testing.T) {
	quotaID := "22222222-2222-2222-2222-222222222222"
	rawRule := map[string]interface{}{
		"id":            "11111111-1111-1111-1111-111111111111",
		"series_id":     quotaID,
		"name":          "Botijao",
		"year":          float64(2026),
		"month":         float64(12),
		"monthly_overrides": map[string]interface{}{
			"202612": map[string]interface{}{"planned_quantity": float64(2), "estimated_unit_price": float64(110)},
		},
	}
	normalizedRule := normalizeEntityData(rawRule)
	ruleBytes, _ := json.Marshal(normalizedRule)
	var parsedRule models.CategoryQuotaRule
	if err := json.Unmarshal(ruleBytes, &parsedRule); err != nil {
		t.Fatalf("failed to unmarshal map monthly_overrides: %v", err)
	}
	if _, ok := parsedRule.MonthlyOverrides["202612"]; !ok {
		t.Fatalf("expected preserved key 202612 in monthly_overrides")
	}

	rawTx := map[string]interface{}{
		"id":                        "33333333-3333-3333-3333-333333333333",
		"accountId":                 "44444444-4444-4444-4444-444444444444",
		"categoryId":                "55555555-5555-5555-5555-555555555555",
		"name":                      "Botijao",
		"amount":                    float64(110),
		"type":                      "expense",
		"linkedQuotaId":             quotaID,
		"linkedQuotaUnits":          float64(1),
		"linkedQuotaYearMonthKey":   float64(202612),
		"transactionOrigin":         "quotaAllocation",
		"linkedEntityID":            quotaID,
	}
	normalizedTx := normalizeEntityData(rawTx)
	txBytes, _ := json.Marshal(normalizedTx)
	var parsedTx models.FinancialTransaction
	if err := json.Unmarshal(txBytes, &parsedTx); err != nil {
		t.Fatalf("failed to unmarshal financial transaction: %v", err)
	}
	if parsedTx.LinkedQuotaID == nil || parsedTx.LinkedQuotaID.String() != quotaID {
		t.Fatalf("expected linked_quota_id=%s, got %v", quotaID, parsedTx.LinkedQuotaID)
	}
	if parsedTx.LinkedQuotaUnits == nil || *parsedTx.LinkedQuotaUnits != 1 {
		t.Fatalf("expected linked_quota_units=1, got %v", parsedTx.LinkedQuotaUnits)
	}
}
