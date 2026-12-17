package tebex_go_test

import "testing"

// Requirements is the registry of requirement IDs exercised by this suite. Every
// entry must be covered by at least one test (via covers), and every covers tag
// must name an entry here; TestTraceability enforces both directions.
var Requirements = map[string]string{
	"IDENT_001":     "Every package returned by GET /packages, GET /categories/* and GET /packages/{packageId} has a non-empty string `ident`.",
	"IDENT_002":     "`ident` has the form {prefix}_{categoryId}_{id}: prefix is pkg|dyn|ext, categoryId is the package's category, a pkg id equals the numeric package id and a dyn id is numeric.",
	"IDENT_003":     "GET /packages/{packageId} accepts an ident and returns the package it identifies.",
	"IDENT_004":     "GET /packages/{packageId} still accepts a numeric ID for standard packages and returns the same ident.",
	"IDENT_005":     "POST /baskets/{basketIdent}/packages accepts an ident in package_id and adds that package (standard and dynamic).",
	"IDENT_006":     "POST /baskets/{basketIdent}/packages still accepts a numeric package_id for standard packages.",
	"IDENT_008":     "POST /baskets/{basketIdent}/packages rejects an unknown or mismatched (wrong category, wrong prefix, unknown id) ident with 400 \"The selected id is invalid.\".",
	"IDENT_009":     "External (ext) packages can be fetched and added to a basket by ident.",
	"IDENT_010":     "POST /baskets/{basketIdent}/packages/remove accepts an ident (standard and dynamic) or a numeric ID (standard) in package_id and removes that package.",
	"IDENT_011":     "PUT /baskets/{basketIdent}/packages/{packageId} accepts an ident (standard and dynamic) or a numeric ID (standard) and sets that package's quantity.",
	"DYNPKG_001":    "PUT /baskets/{basketIdent}/dynamic-packages with basic auth, basket_id, username, a dynamic category_id and packages returns 200 and the packages are listed in that category for that basket only.",
	"DYNPKG_002":    "PUT /baskets/{basketIdent}/dynamic-packages rejects with 422: missing basic auth, empty basket_id, or a non-dynamic category_id.",
	"IDENT_012":     "Remove and update-quantity reject an unknown, mismatched or malformed ident with a 4xx (never 2xx or 5xx) and leave the basket unchanged.",
	"MILESTONE_001": "The spec documents getMilestoneProgram (GET /milestones/program: 200, 404) and getMilestoneProgress (GET /baskets/{basketIdent}/milestones/progress: 200, 400, 401, 404, 422), and the required keys of the Milestones schemas match what the validators enforce.",
	"MILESTONE_002": "A MilestoneProgram has exactly the documented keys with their types, nullability and enums (status draft|active|stopped, rolling_period monthly|annually|null); next_period_start is null exactly when rolling_period is null; milestones are sorted by point_threshold (>= 0) with unique ids.",
	"MILESTONE_003": "A MilestoneReward has type free|unlocked|exclusive|discount; discount_percentage is 100 for free, null for unlocked and exclusive, and strictly between 0 and 100 for discount; milestone_id equals the milestone it is listed under.",
	"MILESTONE_004": "A MilestoneProgress has the documented keys; next_milestone is the lowest milestone above point_balance (null if none) and points_to_next_milestone is the gap to it (null exactly when next_milestone is null); current_milestone, when set, is a program milestone at or below point_balance; every program reward is in exactly one of available/claimed/locked, locked exactly when its milestone is above point_balance, and unlocked rewards are never claimed.",
	"MILESTONE_005": "GET /milestones/program returns 200 with a valid MilestoneProgram whose status is active, or 404 \"No active milestone program\" when the store has none; concurrent requests agree. A 200 decodes into the gen SDK's MilestoneProgramResponse.",
	"MILESTONE_006": "GET /baskets/{basketIdent}/milestones/progress returns 401 \"Basket not authenticated\" for a basket with no authenticated player.",
	"MILESTONE_007": "For an authenticated basket, GET /baskets/{basketIdent}/milestones/progress returns 200 with {\"data\": null} exactly when getMilestoneProgram returns 404, otherwise a valid MilestoneProgress for the same program and the basket's player that decodes into the gen SDK's MilestoneProgressResponse.",
	"MILESTONE_008": "The Milestones endpoints reject bad identifiers: unknown basket 404, malformed basket ident 422, unknown webstore token 404 (both endpoints).",
	"MILESTONE_009": "Package milestone_status is null or locked|available|claimed and deprecated vip_status equals it; both are on every standard (pkg_) package and on no dynamic or external package; purchasable is a boolean when present; with no authenticated basket every reward package is locked (purchasable false unless one of its rewards is free or discount) and every other package has milestone_status null; Basket milestone_summary, when present, matches BasketMilestoneSummary and agrees with getMilestoneProgress.",
}

// covers tags a test with the requirement IDs it verifies. The tags are read
// statically by TestTraceability, so pass string literals.
func covers(t *testing.T, ids ...string) {
	t.Helper()
	for _, id := range ids {
		if _, ok := Requirements[id]; !ok {
			t.Fatalf("covers: unknown requirement %q", id)
		}
	}
	t.Logf("covers %v", ids)
}
