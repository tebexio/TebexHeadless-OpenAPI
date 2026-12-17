package tebex_go_test

// Tests for the Milestones endpoints (MILESTONE_* in requirements.go).
//
// MILESTONE_001–004 and the offline half of MILESTONE_009 are static: they check
// the spec text and exercise the validators in milestones.go against the spec's
// examples and single-condition mutations of them, so they run under -short.
// MILESTONE_005–009 (live) drive the production API like the other live tests
// and skip under -short.
//
// The live tests call the gen SDK (HeadlessAPI.GetMilestoneProgram and
// GetMilestoneProgress). A 200 must also decode into the SDK's response model;
// the hand validators in milestones.go then check what the generated models
// don't (undocumented keys, enums, and the rules between fields).
//
// Accepted constraints:
//   - Which branch of MILESTONE_005/007 runs (active program or not) depends on the
//     test store's state; the suite cannot create or stop a program.
//   - MILESTONE_007 and the basket half of MILESTONE_009 need an authenticated
//     basket: set the `milestonesUsernameId` config variable to a valid platform
//     ID for the store's game type, and the account must allow basket username
//     overrides. They skip otherwise.
//   - The 400 "basket belongs to another account" case of MILESTONE_008 needs a
//     second store and is not tested live; it is documented from the code.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	TebexHeadless "github.com/tebexio/TebexHeadless"
)

// Error titles the API returns (and the spec's error examples show).
const (
	titleNoProgram    = "No active milestone program"
	titleNotAuthed    = "Basket not authenticated"
	titleBadBasket    = "Invalid basket identifier provided"
	titleBadAccount   = "Invalid account identifier provided"
	titleWrongAccount = "This basket doesn't belong to this account"
)

// ---- Fixtures: the spec's examples (headless-api.yaml) ----

const fixtureProgram = `{
  "id": 181,
  "name": "Loyalty Rewards",
  "description": "Earn points on every purchase and unlock rewards.",
  "point_term": "Points",
  "base_earning_rate": 10,
  "include_free_packages": false,
  "free_package_points": 0,
  "start_time": "2026-11-01T00:00:00+00:00",
  "expire_time": null,
  "status": "active",
  "rolling_period": "monthly",
  "current_period_start": "2026-11-01T00:00:00+00:00",
  "next_period_start": "2026-12-01T00:00:00+00:00",
  "milestones": [
    {"id": 12, "name": "Bronze", "image_url": "https://cdn.example.com/milestones/images/abc123.png", "point_threshold": 0,
     "rewards": [{"id": 55, "milestone_id": 12, "package_id": 100, "type": "free", "discount_percentage": 100}]},
    {"id": 13, "name": "Silver", "image_url": null, "point_threshold": 500,
     "rewards": [{"id": 56, "milestone_id": 13, "package_id": 101, "type": "unlocked", "discount_percentage": null},
                 {"id": 57, "milestone_id": 13, "package_id": 102, "type": "exclusive", "discount_percentage": null}]},
    {"id": 14, "name": "Gold", "image_url": null, "point_threshold": 1500,
     "rewards": [{"id": 58, "milestone_id": 14, "package_id": 103, "type": "free", "discount_percentage": 100}]}
  ]
}`

var (
	r55 = `{"id": 55, "milestone_id": 12, "package_id": 100, "type": "free", "discount_percentage": 100}`
	r56 = `{"id": 56, "milestone_id": 13, "package_id": 101, "type": "unlocked", "discount_percentage": null}`
	r57 = `{"id": 57, "milestone_id": 13, "package_id": 102, "type": "exclusive", "discount_percentage": null}`
	r58 = `{"id": 58, "milestone_id": 14, "package_id": 103, "type": "free", "discount_percentage": 100}`

	mBronze = `{"id": 12, "name": "Bronze", "image_url": "https://cdn.example.com/milestones/images/abc123.png", "point_threshold": 0, "rewards": [` + r55 + `]}`
	mSilver = `{"id": 13, "name": "Silver", "image_url": null, "point_threshold": 500, "rewards": [` + r56 + `,` + r57 + `]}`
	mGold   = `{"id": 14, "name": "Gold", "image_url": null, "point_threshold": 1500, "rewards": [` + r58 + `]}`
)

// progressJSON builds a MilestoneProgress over fixtureProgram.
func progressJSON(current, next string, balance int, toNext string, available, claimed, locked []string, reachedAt string) string {
	return fmt.Sprintf(`{"program": %s, "username_id": "76561198000000000", "current_milestone": %s, "next_milestone": %s,
"point_balance": %d, "points_to_next_milestone": %s, "available_rewards": [%s], "claimed_rewards": [%s], "locked_rewards": [%s],
"milestone_reached_at": %s}`, fixtureProgram, current, next, balance, toNext,
		strings.Join(available, ","), strings.Join(claimed, ","), strings.Join(locked, ","), reachedAt)
}

// fixtureProgress is the spec's 620-point example.
var fixtureProgress = progressJSON(mSilver, mGold, 620, "880", []string{r56, r57}, []string{r55}, []string{r58}, `"2026-11-14T18:22:05+00:00"`)

const fixtureSummary = `{"program_id": 181, "point_term": "Points", "point_balance": 620, "current_milestone_id": 13, "next_milestone_id": 14, "points_to_next_milestone": 880}`

// ---- Mutation helpers ----

func mustDecode(t *testing.T, s string) any {
	t.Helper()
	v, err := decodeJSON([]byte(s))
	if err != nil {
		t.Fatalf("fixture is not JSON: %v\n%s", err, s)
	}
	return v
}

// mutated decodes a fresh copy of fixture and applies fn to it.
func mutated(t *testing.T, fixture string, fn func(m map[string]any)) any {
	t.Helper()
	v := mustDecode(t, fixture)
	if fn != nil {
		fn(v.(map[string]any))
	}
	return v
}

func n(s string) json.Number { return json.Number(s) }

func obj(v any) map[string]any { return v.(map[string]any) }
func arr(v any) []any          { return v.([]any) }

type validatorCase struct {
	name  string
	v     any
	valid bool
}

func runValidatorCases(t *testing.T, validate func(string, any) []string, cases []validatorCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			probs := validate("x", tc.v)
			if tc.valid && len(probs) > 0 {
				t.Errorf("want valid, got problems:\n  %s", strings.Join(probs, "\n  "))
			}
			if !tc.valid && len(probs) == 0 {
				t.Errorf("want rejected, but the validator accepted it")
			}
		})
	}
}

// ---- MILESTONE_001: the spec ----

func specText(t *testing.T) string {
	t.Helper()
	path := envOr("E2E_SPEC", "../../headless-api.yaml")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read spec %s (set E2E_SPEC): %v", path, err)
	}
	return string(b)
}

// yamlBlock returns the lines after `header` (a full line) up to the next line at
// the same or a lower indentation.
func yamlBlock(t *testing.T, spec, header string) string {
	t.Helper()
	i := strings.Index(spec, "\n"+header+"\n")
	if i < 0 {
		t.Fatalf("spec has no %q", strings.TrimSpace(header))
	}
	indent := len(header) - len(strings.TrimLeft(header, " "))
	var out []string
	for _, line := range strings.Split(spec[i+len(header)+2:], "\n") {
		trimmed := strings.TrimLeft(line, " ")
		if trimmed != "" && len(line)-len(trimmed) <= indent {
			break
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

var requiredRe = regexp.MustCompile(`(?m)^      required: \[([^\]]*)\]`)

func TestMilestoneSpec(t *testing.T) {
	covers(t, "MILESTONE_001")
	spec := specText(t)

	ops := []struct {
		path, opID string
		codes      []string
		param      bool
		titles     []string
	}{
		{"  /milestones/program:", "getMilestoneProgram", []string{"200", "404"}, false,
			[]string{titleNoProgram, titleBadAccount}},
		{"  /baskets/{basketIdent}/milestones/progress:", "getMilestoneProgress", []string{"200", "400", "401", "404", "422"}, true,
			[]string{titleWrongAccount, titleNotAuthed, titleBadBasket, titleBadAccount}},
	}
	for _, op := range ops {
		block := yamlBlock(t, spec, op.path)
		if !strings.Contains(block, "operationId: "+op.opID) {
			t.Errorf("%s: no operationId %s", op.path, op.opID)
		}
		if !strings.Contains(block, "    get:") {
			t.Errorf("%s: not a GET", op.path)
		}
		responses := yamlBlock(t, block, "      responses:")
		var got []string
		for _, m := range regexp.MustCompile(`(?m)^        '(\d{3})':`).FindAllStringSubmatch(responses, -1) {
			got = append(got, m[1])
		}
		if strings.Join(got, ",") != strings.Join(op.codes, ",") {
			t.Errorf("%s: responses %v, want %v", op.path, got, op.codes)
		}
		if op.param != strings.Contains(block, `$ref: "#/components/parameters/basketIdent"`) {
			t.Errorf("%s: basketIdent parameter declared = %v, want %v", op.path, !op.param, op.param)
		}
		// The error examples show the titles the live tests assert.
		for _, title := range op.titles {
			if !strings.Contains(block, "title: "+title) {
				t.Errorf("%s: no error example with title %q", op.path, title)
			}
		}
	}

	schemas := map[string][]field{
		"MilestoneProgram":       programFields,
		"Milestone":              milestoneFields,
		"MilestoneReward":        rewardFields,
		"MilestoneProgress":      progressFields,
		"BasketMilestoneSummary": summaryFields,
	}
	for name, fields := range schemas {
		block := yamlBlock(t, spec, "    "+name+":")
		m := requiredRe.FindStringSubmatch(block)
		if m == nil {
			t.Errorf("schema %s: no required list", name)
			continue
		}
		var specKeys, ours []string
		for _, k := range strings.Split(m[1], ",") {
			specKeys = append(specKeys, strings.TrimSpace(k))
		}
		for _, f := range fields {
			ours = append(ours, f.name)
		}
		sort.Strings(specKeys)
		sort.Strings(ours)
		if strings.Join(specKeys, ",") != strings.Join(ours, ",") {
			t.Errorf("schema %s: spec requires %v, validator checks %v", name, specKeys, ours)
		}
	}
}

// ---- MILESTONE_002: MilestoneProgram ----

func TestMilestoneProgramValidator(t *testing.T) {
	covers(t, "MILESTONE_002")
	set := func(k string, v any) any {
		return mutated(t, fixtureProgram, func(m map[string]any) { m[k] = v })
	}
	cases := []validatorCase{
		{"spec example", mutated(t, fixtureProgram, nil), true},
		{"legacy tiers alias tolerated", mutated(t, fixtureProgram, func(m map[string]any) { m["tiers"] = m["milestones"] }), true},
		{"no configuration in effect: null earning fields, no milestones", mutated(t, fixtureProgram, func(m map[string]any) {
			m["base_earning_rate"], m["include_free_packages"], m["free_package_points"] = nil, nil, nil
			m["milestones"] = []any{}
		}), true},
		{"one-off campaign: null rolling_period and next_period_start", mutated(t, fixtureProgram, func(m map[string]any) {
			m["rolling_period"], m["next_period_start"] = nil, nil
		}), true},
		{"annual rolling period", set("rolling_period", "annually"), true},
		{"float earning rate", set("base_earning_rate", n("2.5")), true},
		{"equal thresholds keep order", mutated(t, fixtureProgram, func(m map[string]any) {
			obj(arr(m["milestones"])[1])["point_threshold"] = n("0")
		}), true},
		{"adversarial name is still just a string", set("name", `<script>alert(1)</script>'; DROP TABLE vip_programs;--`), true},
		{"max int64 threshold", mutated(t, fixtureProgram, func(m map[string]any) {
			obj(arr(m["milestones"])[2])["point_threshold"] = n("9223372036854775807")
		}), true},

		{"null rolling_period with next_period_start", set("rolling_period", nil), false},
		{"rolling with null next_period_start", set("next_period_start", nil), false},
		{"status not in enum", set("status", "paused"), false},
		{"rolling_period not in enum", set("rolling_period", "weekly"), false},
		{"id as string", set("id", "181"), false},
		{"base_earning_rate as string", set("base_earning_rate", "10"), false},
		{"include_free_packages as number", set("include_free_packages", n("0")), false},
		{"free_package_points not integer", set("free_package_points", n("1.5")), false},
		{"free_package_points negative", set("free_package_points", n("-1")), false},
		{"start_time not a date-time", set("start_time", "yesterday"), false},
		{"milestones not an array", set("milestones", map[string]any{}), false},
		{"undocumented key", set("points_multiplier", n("2")), false},
		{"unsorted milestones", mutated(t, fixtureProgram, func(m map[string]any) {
			ms := arr(m["milestones"])
			ms[0], ms[2] = ms[2], ms[0]
		}), false},
		{"duplicate milestone id", mutated(t, fixtureProgram, func(m map[string]any) {
			obj(arr(m["milestones"])[1])["id"] = n("12")
		}), false},
		{"negative threshold", mutated(t, fixtureProgram, func(m map[string]any) {
			obj(arr(m["milestones"])[0])["point_threshold"] = n("-1")
		}), false},
		{"threshold beyond int64", mutated(t, fixtureProgram, func(m map[string]any) {
			obj(arr(m["milestones"])[2])["point_threshold"] = n("9223372036854775808")
		}), false},
		{"milestone undocumented key", mutated(t, fixtureProgram, func(m map[string]any) {
			obj(arr(m["milestones"])[0])["sort_order"] = n("1")
		}), false},
		{"milestone missing rewards", mutated(t, fixtureProgram, func(m map[string]any) {
			delete(obj(arr(m["milestones"])[0]), "rewards")
		}), false},
		{"not an object", []any{}, false},
		{"null", nil, false},
	}
	// Every key: removing it is rejected; null is accepted exactly when it is
	// documented nullable (the rolling_period/next_period_start pair is covered above).
	for _, f := range programFields {
		f := f
		cases = append(cases, validatorCase{"missing " + f.name, mutated(t, fixtureProgram, func(m map[string]any) { delete(m, f.name) }), false})
		if f.name != "rolling_period" && f.name != "next_period_start" {
			cases = append(cases, validatorCase{"null " + f.name, set(f.name, nil), f.nullable})
		}
	}
	runValidatorCases(t, validateMilestoneProgram, cases)

	t.Run("response envelope", func(t *testing.T) {
		if p := validateMilestoneProgramResponse([]byte(`{"data": ` + fixtureProgram + `}`)); len(p) > 0 {
			t.Errorf("spec example rejected: %v", p)
		}
		for _, body := range []string{`{"data": null}`, `{}`, `{"data": ` + fixtureProgram + `, "meta": {}}`, `not json`, `[]`} {
			if p := validateMilestoneProgramResponse([]byte(body)); len(p) == 0 {
				t.Errorf("accepted %.40q", body)
			}
		}
	})
}

// ---- MILESTONE_003: MilestoneReward ----

func TestMilestoneRewardValidator(t *testing.T) {
	covers(t, "MILESTONE_003")
	reward := func(typ string, pct any, fn func(m map[string]any)) any {
		return mutated(t, r55, func(m map[string]any) {
			m["type"], m["discount_percentage"] = typ, pct
			if fn != nil {
				fn(m)
			}
		})
	}
	parent := int64(12)
	validate := func(path string, v any) []string { return validateMilestoneReward(path, v, &parent) }
	runValidatorCases(t, validate, []validatorCase{
		{"free at 100", reward("free", n("100"), nil), true},
		{"free at 100.0", reward("free", n("100.0"), nil), true},
		{"unlocked with null", reward("unlocked", nil, nil), true},
		{"exclusive with null", reward("exclusive", nil, nil), true},
		{"discount mid", reward("discount", n("50"), nil), true},
		{"discount lower boundary", reward("discount", n("0.01"), nil), true},
		{"discount upper boundary", reward("discount", n("99.99"), nil), true},
		{"legacy tier_id/reward_type tolerated", reward("free", n("100"), func(m map[string]any) {
			m["tier_id"], m["reward_type"] = n("12"), "discount"
		}), true},

		{"free below 100", reward("free", n("50"), nil), false},
		{"free null", reward("free", nil, nil), false},
		{"unlocked with a percentage", reward("unlocked", n("100"), nil), false},
		{"exclusive with zero", reward("exclusive", n("0"), nil), false},
		{"discount at 0", reward("discount", n("0"), nil), false},
		{"discount at 100", reward("discount", n("100"), nil), false},
		{"discount above 100", reward("discount", n("150"), nil), false},
		{"discount null", reward("discount", nil, nil), false},
		{"discount_percentage as string", reward("free", "100", nil), false},
		{"type case differs", reward("Free", n("100"), nil), false},
		{"type empty", reward("", nil, nil), false},
		{"type null", reward("free", n("100"), func(m map[string]any) { m["type"] = nil }), false},
		{"milestone_id is another milestone", reward("free", n("100"), func(m map[string]any) { m["milestone_id"] = n("13") }), false},
		{"package_id as ident string", reward("free", n("100"), func(m map[string]any) { m["package_id"] = "pkg_1_100" }), false},
		{"missing discount_percentage", reward("free", n("100"), func(m map[string]any) { delete(m, "discount_percentage") }), false},
		{"undocumented key", reward("free", n("100"), func(m map[string]any) { m["sort_order"] = n("0") }), false},
	})
}

// ---- MILESTONE_004: MilestoneProgress ----

func TestMilestoneProgressValidator(t *testing.T) {
	covers(t, "MILESTONE_004")
	set := func(k string, v any) any {
		return mutated(t, fixtureProgress, func(m map[string]any) { m[k] = v })
	}
	p := func(s string) any { return mustDecode(t, s) }
	cases := []validatorCase{
		{"spec example", p(fixtureProgress), true},
		{"legacy aliases tolerated", mutated(t, fixtureProgress, func(m map[string]any) {
			m["current_tier"], m["next_tier"], m["points_to_next_tier"], m["tier_reached_at"] =
				m["current_milestone"], m["next_milestone"], m["points_to_next_milestone"], m["milestone_reached_at"]
		}), true},
		{"fresh player at 0 points holds the 0-point milestone",
			p(progressJSON(mBronze, mSilver, 0, "500", []string{r55}, nil, []string{r56, r57, r58}, "null")), true},
		{"fresh player with no milestone held yet",
			p(progressJSON("null", mSilver, 0, "500", []string{r55}, nil, []string{r56, r57, r58}, "null")), true},
		{"exactly at a threshold reaches it",
			p(progressJSON(mSilver, mGold, 500, "1000", []string{r55, r56, r57}, nil, []string{r58}, `"2026-11-14T18:22:05+00:00"`)), true},
		{"one point below a threshold",
			p(progressJSON(mBronze, mSilver, 499, "1", []string{r55}, nil, []string{r56, r57, r58}, "null")), true},
		{"highest milestone reached: no next",
			p(progressJSON(mGold, "null", 1500, "null", []string{r56, r58}, []string{r55, r57}, nil, `"2026-11-20T10:00:00+00:00"`)), true},
		{"far above the highest milestone",
			p(progressJSON(mGold, "null", 9223372036854775807, "null", []string{r55, r56, r57, r58}, nil, nil, `"2026-11-20T10:00:00+00:00"`)), true},

		{"next set but nothing above the balance",
			p(progressJSON(mGold, mGold, 1500, "0", []string{r55, r56, r57, r58}, nil, nil, "null")), false},
		{"next null but a milestone is above the balance", set("next_milestone", nil), false},
		{"next is not the lowest milestone above the balance",
			p(progressJSON(mBronze, mGold, 400, "1100", []string{r55}, nil, []string{r56, r57, r58}, "null")), false},
		{"points_to_next wrong", set("points_to_next_milestone", n("881")), false},
		{"points_to_next null while next set", set("points_to_next_milestone", nil), false},
		{"points_to_next set while next null",
			p(progressJSON(mGold, "null", 1500, "0", []string{r55, r56, r57, r58}, nil, nil, "null")), false},
		{"current milestone above the balance",
			p(progressJSON(mGold, mGold, 620, "880", []string{r56, r57}, []string{r55}, []string{r58}, "null")), false},
		{"current milestone not in the program", mutated(t, fixtureProgress, func(m map[string]any) {
			obj(m["current_milestone"])["id"] = n("99")
			for _, r := range arr(obj(m["current_milestone"])["rewards"]) {
				obj(r)["milestone_id"] = n("99")
			}
		}), false},
		{"reward in two buckets",
			p(progressJSON(mSilver, mGold, 620, "880", []string{r56, r57, r55}, []string{r55}, []string{r58}, "null")), false},
		{"reward in no bucket",
			p(progressJSON(mSilver, mGold, 620, "880", []string{r56, r57}, []string{r55}, nil, "null")), false},
		{"reached reward listed as locked",
			p(progressJSON(mSilver, mGold, 620, "880", []string{r56}, []string{r55}, []string{r57, r58}, "null")), false},
		{"unreached reward listed as available",
			p(progressJSON(mSilver, mGold, 620, "880", []string{r56, r57, r58}, []string{r55}, nil, "null")), false},
		{"unreached reward listed as claimed",
			p(progressJSON(mSilver, mGold, 620, "880", []string{r56, r57}, []string{r55, r58}, nil, "null")), false},
		{"unlocked reward claimed",
			p(progressJSON(mSilver, mGold, 620, "880", []string{r57}, []string{r55, r56}, []string{r58}, "null")), false},
		{"bucket reward not in the program", mutated(t, fixtureProgress, func(m map[string]any) {
			m["locked_rewards"] = append(arr(m["locked_rewards"]), mustDecode(t, `{"id": 99, "milestone_id": 14, "package_id": 1, "type": "unlocked", "discount_percentage": null}`))
		}), false},
		{"bucket reward differs from the program's", mutated(t, fixtureProgress, func(m map[string]any) {
			obj(arr(m["claimed_rewards"])[0])["package_id"] = n("999")
		}), false},
		{"negative balance", p(progressJSON("null", mBronze, -1, "1", nil, nil, []string{r55, r56, r57, r58}, "null")), false},
		{"empty username_id", set("username_id", ""), false},
		{"numeric username_id", set("username_id", n("76561198000000000")), false},
		{"milestone_reached_at not a date-time", set("milestone_reached_at", "2026-11-14"), false},
		{"invalid nested program", mutated(t, fixtureProgress, func(m map[string]any) { obj(m["program"])["status"] = "bogus" }), false},
		{"undocumented key", set("rank", n("1")), false},
		{"buckets not arrays", set("claimed_rewards", nil), false},
	}
	for _, f := range progressFields {
		f := f
		cases = append(cases, validatorCase{"missing " + f.name, mutated(t, fixtureProgress, func(m map[string]any) { delete(m, f.name) }), false})
	}
	runValidatorCases(t, validateMilestoneProgress, cases)

	t.Run("response envelope", func(t *testing.T) {
		if has, p := validateMilestoneProgressResponse([]byte(`{"data": ` + fixtureProgress + `}`)); !has || len(p) > 0 {
			t.Errorf("spec example: hasProgram=%v problems=%v", has, p)
		}
		if has, p := validateMilestoneProgressResponse([]byte(`{"data": null}`)); has || len(p) > 0 {
			t.Errorf(`{"data": null}: hasProgram=%v problems=%v`, has, p)
		}
		for _, body := range []string{`{}`, `{"data": []}`, `{"data": null, "error": "x"}`, `null`, ``} {
			if _, p := validateMilestoneProgressResponse([]byte(body)); len(p) == 0 {
				t.Errorf("accepted %.40q", body)
			}
		}
	})
}

// ---- MILESTONE_009 (offline): Package and Basket fields ----

func TestPackageAndBasketMilestoneFieldsValidator(t *testing.T) {
	covers(t, "MILESTONE_009")
	pkg := func(fields map[string]any) map[string]any {
		m := map[string]any{"id": n("1"), "name": "x"}
		for k, v := range fields {
			m[k] = v
		}
		return m
	}
	pkgCases := []struct {
		name  string
		pkg   map[string]any
		valid bool
	}{
		{"no milestone fields (dynamic/external package)", pkg(nil), true},
		{"null status", pkg(map[string]any{"milestone_status": nil, "vip_status": nil}), true},
		{"locked and not purchasable", pkg(map[string]any{"milestone_status": "locked", "vip_status": "locked", "purchasable": false}), true},
		{"available", pkg(map[string]any{"milestone_status": "available", "vip_status": "available", "purchasable": true}), true},
		{"claimed", pkg(map[string]any{"milestone_status": "claimed", "vip_status": "claimed"}), true},
		{"status without the deprecated alias", pkg(map[string]any{"milestone_status": "claimed"}), true},

		{"status not in enum", pkg(map[string]any{"milestone_status": "unlocked", "vip_status": "unlocked"}), false},
		{"status not a string", pkg(map[string]any{"milestone_status": n("1"), "vip_status": n("1")}), false},
		{"alias disagrees", pkg(map[string]any{"milestone_status": "locked", "vip_status": "available"}), false},
		{"alias set, status null", pkg(map[string]any{"milestone_status": nil, "vip_status": "locked"}), false},
		{"alias without status", pkg(map[string]any{"vip_status": nil}), false},
		{"purchasable as string", pkg(map[string]any{"purchasable": "true"}), false},
		{"purchasable null", pkg(map[string]any{"purchasable": nil}), false},

		{"standard package with both fields", pkg(map[string]any{"ident": "pkg_1_2", "milestone_status": nil, "vip_status": nil}), true},
		{"dynamic package without them", pkg(map[string]any{"ident": "dyn_1_2"}), true},
		{"external package without them", pkg(map[string]any{"ident": "ext_10_abc"}), true},
		{"standard package missing milestone_status", pkg(map[string]any{"ident": "pkg_1_2", "vip_status": nil}), false},
		{"standard package missing vip_status", pkg(map[string]any{"ident": "pkg_1_2", "milestone_status": nil}), false},
		{"dynamic package with milestone_status", pkg(map[string]any{"ident": "dyn_1_2", "milestone_status": nil, "vip_status": nil}), false},
		{"external package with vip_status only", pkg(map[string]any{"ident": "ext_10_abc", "vip_status": nil}), false},
	}
	for _, tc := range pkgCases {
		t.Run("package/"+tc.name, func(t *testing.T) {
			probs := validatePackageMilestoneFields("pkg", tc.pkg)
			if tc.valid != (len(probs) == 0) {
				t.Errorf("valid=%v, problems=%v", tc.valid, probs)
			}
		})
	}

	set := func(k string, v any) any {
		return mutated(t, fixtureSummary, func(m map[string]any) { m[k] = v })
	}
	cases := []validatorCase{
		{"620 points", mustDecode(t, fixtureSummary), true},
		{"highest milestone reached", mutated(t, fixtureSummary, func(m map[string]any) {
			m["next_milestone_id"], m["points_to_next_milestone"] = nil, nil
		}), true},
		{"no milestone held", set("current_milestone_id", nil), true},
		{"one point to go", set("points_to_next_milestone", n("1")), true},

		{"zero points to go", set("points_to_next_milestone", n("0")), false},
		{"points to go without a next milestone", set("next_milestone_id", nil), false},
		{"next milestone without points to go", set("points_to_next_milestone", nil), false},
		{"negative balance", set("point_balance", n("-5")), false},
		{"program_id as string", set("program_id", "181"), false},
		{"null point_term", set("point_term", nil), false},
		{"legacy key is undocumented here", set("current_tier_id", n("13")), false},
	}
	for _, f := range summaryFields {
		f := f
		cases = append(cases, validatorCase{"missing " + f.name, mutated(t, fixtureSummary, func(m map[string]any) { delete(m, f.name) }), false})
	}
	runValidatorCases(t, validateBasketMilestoneSummary, cases)
}

// ---- Live tests ----

// milestoneProgram calls getMilestoneProgram through the SDK. On a 200 the SDK
// must have decoded the body into MilestoneProgramResponse; resp is nil otherwise.
func (e *identEnv) milestoneProgram(t *testing.T, ctx context.Context) (*capture, *TebexHeadless.MilestoneProgramResponse) {
	t.Helper()
	var resp *TebexHeadless.MilestoneProgramResponse
	var sdkErr error
	c := e.call(t, func() error {
		resp, _, sdkErr = e.client.HeadlessAPI.GetMilestoneProgram(ctx).Execute()
		return sdkErr
	})
	wantSDKDecoded(t, "getMilestoneProgram", c, resp != nil, sdkErr)
	return c, resp
}

// milestoneProgress calls getMilestoneProgress through the SDK; see milestoneProgram.
func (e *identEnv) milestoneProgress(t *testing.T, ctx context.Context, basketIdent string) (*capture, *TebexHeadless.MilestoneProgressResponse) {
	t.Helper()
	var resp *TebexHeadless.MilestoneProgressResponse
	var sdkErr error
	c := e.call(t, func() error {
		resp, _, sdkErr = e.client.HeadlessAPI.GetMilestoneProgress(ctx, basketIdent).Execute()
		return sdkErr
	})
	wantSDKDecoded(t, "getMilestoneProgress", c, resp != nil, sdkErr)
	return c, resp
}

// wantSDKDecoded fails a 200 the gen SDK could not decode into its documented
// response model. Non-2xx responses are SDK errors by design and are not checked here.
func wantSDKDecoded(t *testing.T, op string, c *capture, decoded bool, err error) {
	t.Helper()
	if c.status == http.StatusOK && (err != nil || !decoded) {
		t.Errorf("%s 200: the SDK could not decode the response model: %v\nbody: %s", op, err, snippet(c.respBody))
	}
}

func wantProblems(t *testing.T, what string, probs []string) {
	t.Helper()
	if len(probs) > 0 {
		t.Errorf("%s does not match the spec:\n  %s", what, strings.Join(probs, "\n  "))
	}
}

// errorTitle returns an RFC error body's title.
func errorTitle(c *capture) string {
	var e struct {
		Title string `json:"title"`
	}
	_ = json.Unmarshal(c.respBody, &e)
	return e.Title
}

// programState fetches getMilestoneProgram and returns whether the store has an
// active program, failing on anything but a valid 200 or the documented 404.
func (e *identEnv) programState(t *testing.T) (active bool, programID int64) {
	t.Helper()
	c, resp := e.milestoneProgram(t, e.ctx)
	switch c.status {
	case http.StatusOK:
		wantProblems(t, "getMilestoneProgram 200", validateMilestoneProgramResponse(c.respBody))
		if resp == nil {
			t.FailNow() // wantSDKDecoded has reported it
		}
		if got := resp.Data.GetStatus(); got != "active" {
			t.Errorf("getMilestoneProgram: status %v, want active", got)
		}
		return true, int64(resp.Data.GetId())
	case http.StatusNotFound:
		if got := errorTitle(c); got != titleNoProgram {
			t.Errorf("getMilestoneProgram 404: title %q, want %q", got, titleNoProgram)
		}
		return false, 0
	default:
		t.Fatalf("getMilestoneProgram: status %d, want 200 or 404\nbody: %s", c.status, snippet(c.respBody))
		return false, 0
	}
}

func TestGetMilestoneProgram(t *testing.T) {
	covers(t, "MILESTONE_005")
	e := newIdentEnv(t)
	active, _ := e.programState(t)
	t.Logf("store has an active program: %v", active)

	// Concurrent reads must agree with each other and with the first read. Each
	// goroutine has its own client, since a capturing transport records one call.
	const workers = 5
	var wg sync.WaitGroup
	statuses := make([]int, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			client, tr, ctx := newClient(t, e.cfg)
			resp, _, err := client.HeadlessAPI.GetMilestoneProgram(ctx).Execute()
			if tr.last == nil {
				t.Errorf("concurrent request %d not sent: %v", i, err)
				return
			}
			statuses[i] = tr.last.status
			wantSDKDecoded(t, fmt.Sprintf("concurrent getMilestoneProgram %d", i), tr.last, resp != nil, err)
		}(i)
	}
	wg.Wait()
	want := map[bool]int{true: http.StatusOK, false: http.StatusNotFound}[active]
	for i, s := range statuses {
		if s != want {
			t.Errorf("concurrent request %d: status %d, want %d", i, s, want)
		}
	}
}

func TestMilestoneProgressUnauthenticated(t *testing.T) {
	covers(t, "MILESTONE_006")
	e := newIdentEnv(t)
	c, _ := e.milestoneProgress(t, e.ctx, e.newBasket(t))
	wantStatus(t, c, http.StatusUnauthorized)
	if got := errorTitle(c); got != titleNotAuthed {
		t.Errorf("title %q, want %q", got, titleNotAuthed)
	}
}

// authenticatedBasket creates a basket for the configured milestonesUsernameId
// (basic auth + username_id), skipping when that isn't configured or the account
// can't set basket usernames.
func (e *identEnv) authenticatedBasket(t *testing.T) (ident, usernameID string) {
	t.Helper()
	usernameID = e.cfg.Variables["milestonesUsernameId"]
	if usernameID == "" {
		t.Skip("config variable milestonesUsernameId is not set; cannot create an authenticated basket")
	}
	body := TebexHeadless.NewCreateBasketRequest()
	body.SetCompleteUrl("https://example.tebex.io/complete")
	body.SetCancelUrl("https://example.tebex.io/cancel")
	body.SetUsernameId(usernameID)
	c := e.call(t, func() error {
		_, _, err := e.client.HeadlessAPI.CreateBasket(e.ctx).CreateBasketRequest(*body).Execute()
		return err
	})
	wantStatus(t, c, http.StatusOK)
	var env struct {
		Data struct {
			Ident      string `json:"ident"`
			UsernameID any    `json:"username_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(c.respBody, &env); err != nil || env.Data.Ident == "" {
		t.Fatalf("createBasket: no ident in response: %s", snippet(c.respBody))
	}
	if env.Data.UsernameID == nil || fmt.Sprint(env.Data.UsernameID) == "" {
		t.Skip("createBasket ignored username_id: the account can't set basket usernames")
	}
	return env.Data.Ident, usernameID
}

func TestMilestoneProgressAuthenticated(t *testing.T) {
	covers(t, "MILESTONE_007", "MILESTONE_009")
	e := newIdentEnv(t)
	basket, usernameID := e.authenticatedBasket(t)
	active, programID := e.programState(t)

	c, resp := e.milestoneProgress(t, e.ctx, basket)
	wantStatus(t, c, http.StatusOK)
	hasProgram, probs := validateMilestoneProgressResponse(c.respBody)
	wantProblems(t, "getMilestoneProgress 200", probs)
	if hasProgram != active {
		t.Fatalf("progress data present = %v, but getMilestoneProgram says active = %v", hasProgram, active)
	}

	// The basket's milestone_summary is present exactly when there is progress, and agrees with it.
	b := e.call(t, func() error { _, _, err := e.client.HeadlessAPI.GetBasket(e.ctx, basket).Execute(); return err })
	wantStatus(t, b, http.StatusOK)
	bv, err := decodeJSON(b.respBody)
	if err != nil {
		t.Fatalf("getBasket: %v", err)
	}
	summary, hasSummary := obj(obj(bv)["data"])["milestone_summary"]
	if hasSummary != active {
		t.Fatalf("basket milestone_summary present = %v, want %v", hasSummary, active)
	}
	if !active {
		return
	}

	if resp == nil || !resp.Data.IsSet() || resp.Data.Get() == nil {
		t.Fatalf("getMilestoneProgress: SDK model has no data, but the body does: %s", snippet(c.respBody))
	}
	progress := resp.Data.Get()
	if got := int64(progress.Program.GetId()); got != programID {
		t.Errorf("progress program.id %d, want %d (getMilestoneProgram)", got, programID)
	}
	if got := progress.GetUsernameId(); got != usernameID {
		t.Errorf("progress username_id %q, want %q", got, usernameID)
	}

	wantProblems(t, "basket milestone_summary", validateBasketMilestoneSummary("milestone_summary", summary))
	s := obj(summary)
	nilOrInt := func(v any) any {
		if v == nil {
			return nil
		}
		return intOf(v)
	}
	var wantNext, wantToNext any
	if next := progress.NextMilestone.Get(); next != nil {
		wantNext = int64(next.GetId())
	}
	if toNext := progress.PointsToNextMilestone.Get(); toNext != nil {
		wantToNext = int64(*toNext)
	}
	checks := []struct {
		name      string
		got, want any
	}{
		{"program_id", intOf(s["program_id"]), programID},
		{"point_balance", intOf(s["point_balance"]), int64(progress.GetPointBalance())},
		{"next_milestone_id", nilOrInt(s["next_milestone_id"]), wantNext},
		{"points_to_next_milestone", nilOrInt(s["points_to_next_milestone"]), wantToNext},
	}
	for _, ck := range checks {
		if fmt.Sprint(ck.got) != fmt.Sprint(ck.want) {
			t.Errorf("milestone_summary.%s = %v, progress says %v", ck.name, ck.got, ck.want)
		}
	}
}

func TestMilestoneEndpointsRejectBadIdentifiers(t *testing.T) {
	covers(t, "MILESTONE_008")
	e := newIdentEnv(t)
	unknownAccount := context.WithValue(e.ctx, TebexHeadless.ContextServerVariables, map[string]string{"token": "zzzz-00000000000000000000000000000000000000"})
	basket := e.newBasket(t) // a real basket, so only the account is unknown

	cases := []struct {
		name   string
		c      func(t *testing.T) *capture
		status int
		title  string
	}{
		{"progress: unknown basket", func(t *testing.T) *capture {
			c, _ := e.milestoneProgress(t, e.ctx, "zzzz-0000000000000000000000000000000000000000")
			return c
		}, http.StatusNotFound, titleBadBasket},
		{"progress: malformed basket", func(t *testing.T) *capture {
			c, _ := e.milestoneProgress(t, e.ctx, "nohyphen")
			return c
		}, http.StatusUnprocessableEntity, titleBadBasket},
		{"progress: unknown account", func(t *testing.T) *capture {
			c, _ := e.milestoneProgress(t, unknownAccount, basket)
			return c
		}, http.StatusNotFound, titleBadAccount},
		{"program: unknown account", func(t *testing.T) *capture {
			c, _ := e.milestoneProgram(t, unknownAccount)
			return c
		}, http.StatusNotFound, titleBadAccount},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.c(t)
			wantStatus(t, c, tc.status)
			if got := errorTitle(c); got != tc.title {
				t.Errorf("title %q, want %q", got, tc.title)
			}
		})
	}
}

// anonymousRewardRules returns, for the active program's reward packages, whether
// each must report purchasable false to a player with no milestones: true unless
// one of its rewards is free or discount (those stay purchasable at full price).
func anonymousRewardRules(t *testing.T, e *identEnv) (blocked map[int64]bool, active bool) {
	t.Helper()
	c, resp := e.milestoneProgram(t, e.ctx)
	if c.status != http.StatusOK || resp == nil {
		return nil, false
	}
	blocked = map[int64]bool{}
	for _, m := range resp.Data.GetMilestones() {
		for _, r := range m.GetRewards() {
			id := int64(r.GetPackageId())
			gated := r.GetType() == "exclusive" || r.GetType() == "unlocked"
			if prev, seen := blocked[id]; seen {
				blocked[id] = prev && gated
			} else {
				blocked[id] = gated
			}
		}
	}
	return blocked, true
}

func TestPackageMilestoneFields(t *testing.T) {
	covers(t, "MILESTONE_009")
	e := newIdentEnv(t)
	basket := e.newBasket(t) // unauthenticated: the player holds no milestones
	rewardPackages, active := anonymousRewardRules(t, e)
	t.Logf("store has an active program: %v (%d reward packages)", active, len(rewardPackages))
	for _, src := range []struct {
		name string
		do   func() error
	}{
		{"GET /packages", func() error { _, _, err := e.client.HeadlessAPI.GetAllPackages(e.ctx).Execute(); return err }},
		{"GET /packages?basketIdent", func() error {
			_, _, err := e.client.HeadlessAPI.GetPackagesForBasket(e.ctx, basket).Execute()
			return err
		}},
	} {
		c := e.call(t, src.do)
		wantStatus(t, c, http.StatusOK)
		v, err := decodeJSON(c.respBody)
		if err != nil {
			t.Fatalf("%s: %v", src.name, err)
		}
		for i, p := range arr(obj(v)["data"]) {
			pkg := obj(p)
			where := fmt.Sprintf("%s data[%d]", src.name, i)
			wantProblems(t, where, validatePackageMilestoneFields("package", pkg))
			if ident, _ := pkg["ident"].(string); !strings.HasPrefix(ident, "pkg_") {
				continue
			}
			gated, isReward := rewardPackages[intOf(pkg["id"])]
			switch {
			case !isReward && pkg["milestone_status"] != nil:
				t.Errorf("%s: milestone_status %v on a package that is not a reward, want null", where, pkg["milestone_status"])
			case isReward && pkg["milestone_status"] != "locked":
				t.Errorf("%s: reward package has milestone_status %v with no authenticated player, want locked", where, pkg["milestone_status"])
			case isReward && gated && pkg["purchasable"] != false:
				t.Errorf("%s: locked exclusive/unlocked reward has purchasable %v, want false", where, pkg["purchasable"])
			}
		}
	}
}
