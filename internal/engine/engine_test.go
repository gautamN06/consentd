package engine

import "testing"

type fakeConsents map[[2]string]bool

func (f fakeConsents) Consent(userID, purpose string) (granted, found bool) {
	granted, found = f[[2]string{userID, purpose}]
	return
}

var testRules = []Rule{
	{ID: "analytics-ok", Region: "*", DataCategory: "*", Purpose: "analytics", Effect: EffectAllow, Priority: 1},
	{ID: "eu-ads-need-consent", Region: "EU", DataCategory: "*", Purpose: "advertising", Effect: EffectRequireConsent, Priority: 10},
	{ID: "no-health-ads", Region: "*", DataCategory: "health", Purpose: "advertising", Effect: EffectDeny, Priority: 100},
	{ID: "tie-allow", Region: "US", DataCategory: "email", Purpose: "newsletter", Effect: EffectAllow, Priority: 5},
	{ID: "tie-deny", Region: "US", DataCategory: "email", Purpose: "newsletter", Effect: EffectDeny, Priority: 5},
	{ID: "no-location-ads", Region: "*", DataCategory: "location", Purpose: "advertising", Effect: EffectDeny, Priority: 100},
}

func TestDecide(t *testing.T) {
	consents := fakeConsents{
		{"u-granted", "advertising"}:   true,
		{"u-withdrawn", "advertising"}: false,
	}

	tests := []struct {
		name    string
		req     Request
		allowed bool
	}{
		{"wildcard allow", Request{"u1", "US", "email", "analytics"}, true},
		{"no matching rule is default deny", Request{"u1", "US", "email", "data_sale"}, false},
		{"consent required and granted", Request{"u-granted", "EU", "email", "advertising"}, true},
		{"consent required and withdrawn", Request{"u-withdrawn", "EU", "email", "advertising"}, false},
		{"consent required and none on record", Request{"u-new", "EU", "email", "advertising"}, false},
		{"higher priority deny beats consent", Request{"u-granted", "EU", "health", "advertising"}, false},
		{"tie on priority: deny wins", Request{"u1", "US", "email", "newsletter"}, false},
		{"location ads are denied even with consent", Request{"u-granted", "EU", "location", "advertising"}, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Decide(testRules, consents, tc.req)
			if got.Allowed != tc.allowed {
				t.Fatalf("Allowed = %v, want %v (reason: %s)", got.Allowed, tc.allowed, got.Reason)
			}
			if len(got.Trace) == 0 {
				t.Fatal("decision has an empty trace")
			}
		})
	}
}

func TestTraceMarksMatchedRules(t *testing.T) {
	got := Decide(testRules, fakeConsents{}, Request{"u1", "US", "email", "analytics"})
	matched := 0
	for _, s := range got.Trace {
		if s.RuleID == "analytics-ok" && s.Matched {
			matched++
		}
	}
	if matched == 0 {
		t.Fatalf("expected analytics-ok to be marked matched in trace: %+v", got.Trace)
	}
}

func TestValidate(t *testing.T) {
	if err := (Request{}).Validate(); err == nil {
		t.Fatal("empty request should be invalid")
	}
	if err := (Request{"u", "EU", "email", "analytics"}).Validate(); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
}

func BenchmarkDecide(b *testing.B) {
	consents := fakeConsents{{"u1", "advertising"}: true}
	req := Request{"u1", "EU", "email", "advertising"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		Decide(testRules, consents, req)
	}
}
