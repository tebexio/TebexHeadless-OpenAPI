package tebex_go_test

// Validators for the Milestones responses (MILESTONE_* in requirements.go). The live
// tests call the gen SDK, whose models check required keys and types on decode but
// ignore undocumented keys, don't enforce enums and know nothing of the rules
// between fields. So responses are also checked against the documented schema
// (headless-api.yaml: MilestoneProgram, Milestone, MilestoneReward,
// MilestoneProgress, BasketMilestoneSummary) by hand: every documented key present
// with its documented type, nullability and enum, no undocumented keys, plus the
// cross-field rules the spec states. Each validator returns a list of problems;
// empty means valid.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type kind int

const (
	kInt kind = iota
	kNum
	kStr
	kBool
	kTime
	kArr
	kObj
)

func (k kind) String() string {
	return [...]string{"integer", "number", "string", "boolean", "date-time string", "array", "object"}[k]
}

type field struct {
	name     string
	kind     kind
	nullable bool
	enum     []string
}

// legacyAliases are pre-rename VIP keys the API still returns alongside the
// milestone-named ones while storefronts migrate. They are deliberately not
// documented, so they are tolerated (not required, not type-checked) rather than
// flagged as undocumented.
var (
	legacyProgramKeys  = map[string]bool{"tiers": true}
	legacyRewardKeys   = map[string]bool{"tier_id": true, "reward_type": true}
	legacyProgressKeys = map[string]bool{"current_tier": true, "next_tier": true, "points_to_next_tier": true, "tier_reached_at": true}
)

var (
	programFields = []field{
		{"id", kInt, false, nil},
		{"name", kStr, false, nil},
		{"description", kStr, true, nil},
		{"point_term", kStr, false, nil},
		{"base_earning_rate", kNum, true, nil},
		{"include_free_packages", kBool, true, nil},
		{"free_package_points", kInt, true, nil},
		{"start_time", kTime, true, nil},
		{"expire_time", kTime, true, nil},
		{"status", kStr, false, []string{"draft", "active", "stopped"}},
		{"rolling_period", kStr, true, []string{"monthly", "annually"}},
		{"current_period_start", kTime, false, nil},
		{"next_period_start", kTime, true, nil},
		{"milestones", kArr, false, nil},
	}
	milestoneFields = []field{
		{"id", kInt, false, nil},
		{"name", kStr, false, nil},
		{"image_url", kStr, true, nil},
		{"point_threshold", kInt, false, nil},
		{"rewards", kArr, false, nil},
	}
	rewardFields = []field{
		{"id", kInt, false, nil},
		{"milestone_id", kInt, false, nil},
		{"package_id", kInt, false, nil},
		{"type", kStr, false, []string{"free", "unlocked", "exclusive", "discount"}},
		{"discount_percentage", kNum, true, nil},
	}
	progressFields = []field{
		{"program", kObj, false, nil},
		{"username_id", kStr, false, nil},
		{"current_milestone", kObj, true, nil},
		{"next_milestone", kObj, true, nil},
		{"point_balance", kInt, false, nil},
		{"points_to_next_milestone", kInt, true, nil},
		{"available_rewards", kArr, false, nil},
		{"claimed_rewards", kArr, false, nil},
		{"locked_rewards", kArr, false, nil},
		{"milestone_reached_at", kTime, true, nil},
	}
	summaryFields = []field{
		{"program_id", kInt, false, nil},
		{"point_term", kStr, false, nil},
		{"point_balance", kInt, false, nil},
		{"current_milestone_id", kInt, true, nil},
		{"next_milestone_id", kInt, true, nil},
		{"points_to_next_milestone", kInt, true, nil},
	}
)

// decodeJSON decodes with UseNumber so integers and non-integers stay distinguishable.
func decodeJSON(b []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

func isInt(v any) bool {
	n, ok := v.(json.Number)
	if !ok {
		return false
	}
	_, err := n.Int64()
	return err == nil
}

func num(v any) float64 {
	f, _ := v.(json.Number).Float64()
	return f
}

func intOf(v any) int64 {
	n, _ := v.(json.Number).Int64()
	return n
}

func kindMatches(k kind, v any) bool {
	switch k {
	case kInt:
		return isInt(v)
	case kNum:
		_, ok := v.(json.Number)
		return ok
	case kStr:
		_, ok := v.(string)
		return ok
	case kBool:
		_, ok := v.(bool)
		return ok
	case kTime:
		s, ok := v.(string)
		if !ok {
			return false
		}
		_, err := time.Parse(time.RFC3339, s)
		return err == nil
	case kArr:
		_, ok := v.([]any)
		return ok
	case kObj:
		_, ok := v.(map[string]any)
		return ok
	}
	return false
}

// checkObject checks v is an object with exactly the documented fields (plus any
// tolerated legacy keys), each of the documented type, nullability and enum.
func checkObject(path string, v any, fields []field, legacy map[string]bool) (map[string]any, []string) {
	obj, ok := v.(map[string]any)
	if !ok {
		return nil, []string{fmt.Sprintf("%s: want object, got %T", path, v)}
	}
	var probs []string
	known := map[string]bool{}
	for _, f := range fields {
		known[f.name] = true
		val, present := obj[f.name]
		switch {
		case !present:
			probs = append(probs, fmt.Sprintf("%s.%s: missing", path, f.name))
		case val == nil:
			if !f.nullable {
				probs = append(probs, fmt.Sprintf("%s.%s: null but not nullable", path, f.name))
			}
		case !kindMatches(f.kind, val):
			probs = append(probs, fmt.Sprintf("%s.%s: %v is not a %s", path, f.name, val, f.kind))
		case f.enum != nil && !contains(f.enum, val.(string)):
			probs = append(probs, fmt.Sprintf("%s.%s: %q not in %v", path, f.name, val, f.enum))
		}
	}
	var extra []string
	for k := range obj {
		if !known[k] && !legacy[k] {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	for _, k := range extra {
		probs = append(probs, fmt.Sprintf("%s.%s: undocumented key", path, k))
	}
	return obj, probs
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// validateMilestoneReward checks a MilestoneReward. parentID, when non-nil, is the
// milestone the reward is listed under and must equal its milestone_id.
func validateMilestoneReward(path string, v any, parentID *int64) []string {
	r, probs := checkObject(path, v, rewardFields, legacyRewardKeys)
	if r == nil || len(probs) > 0 {
		return probs
	}
	if parentID != nil && intOf(r["milestone_id"]) != *parentID {
		probs = append(probs, fmt.Sprintf("%s.milestone_id: %v, but listed under milestone %d", path, r["milestone_id"], *parentID))
	}
	pct := r["discount_percentage"]
	switch t := r["type"].(string); t {
	case "free":
		if pct == nil || num(pct) != 100 {
			probs = append(probs, fmt.Sprintf("%s: free reward must have discount_percentage 100, got %v", path, pct))
		}
	case "unlocked", "exclusive":
		if pct != nil {
			probs = append(probs, fmt.Sprintf("%s: %s reward must have null discount_percentage, got %v", path, t, pct))
		}
	case "discount":
		if pct == nil || num(pct) <= 0 || num(pct) >= 100 {
			probs = append(probs, fmt.Sprintf("%s: discount reward must have 0 < discount_percentage < 100, got %v", path, pct))
		}
	}
	return probs
}

func validateMilestone(path string, v any) []string {
	m, probs := checkObject(path, v, milestoneFields, nil)
	if m == nil || len(probs) > 0 {
		return probs
	}
	if intOf(m["point_threshold"]) < 0 {
		probs = append(probs, fmt.Sprintf("%s.point_threshold: negative", path))
	}
	id := intOf(m["id"])
	for i, r := range m["rewards"].([]any) {
		probs = append(probs, validateMilestoneReward(fmt.Sprintf("%s.rewards[%d]", path, i), r, &id)...)
	}
	return probs
}

// validateMilestoneProgram checks a MilestoneProgram, including that milestones are
// sorted by point_threshold with unique ids and that next_period_start is null
// exactly when rolling_period is null.
func validateMilestoneProgram(path string, v any) []string {
	p, probs := checkObject(path, v, programFields, legacyProgramKeys)
	if p == nil || len(probs) > 0 {
		return probs
	}
	if (p["rolling_period"] == nil) != (p["next_period_start"] == nil) {
		probs = append(probs, fmt.Sprintf("%s: next_period_start must be null exactly when rolling_period is null (rolling_period=%v, next_period_start=%v)", path, p["rolling_period"], p["next_period_start"]))
	}
	if fpp := p["free_package_points"]; fpp != nil && intOf(fpp) < 0 {
		probs = append(probs, fmt.Sprintf("%s.free_package_points: negative", path))
	}
	seen := map[int64]bool{}
	last := int64(math.MinInt64)
	for i, m := range p["milestones"].([]any) {
		mp := fmt.Sprintf("%s.milestones[%d]", path, i)
		mprobs := validateMilestone(mp, m)
		probs = append(probs, mprobs...)
		if len(mprobs) > 0 {
			continue
		}
		mo := m.(map[string]any)
		id, th := intOf(mo["id"]), intOf(mo["point_threshold"])
		if seen[id] {
			probs = append(probs, fmt.Sprintf("%s.id: duplicate milestone id %d", mp, id))
		}
		seen[id] = true
		if th < last {
			probs = append(probs, fmt.Sprintf("%s: milestones not sorted by point_threshold (%d after %d)", mp, th, last))
		}
		last = th
	}
	return probs
}

type progMilestone struct {
	id, threshold int64
}

// validateMilestoneProgress checks a MilestoneProgress and the rules the spec states
// between its fields: next_milestone is the lowest milestone above point_balance,
// points_to_next_milestone is the gap to it (null exactly when it is null),
// current_milestone is a program milestone at or below the balance, and every
// program reward is in exactly one of available/claimed/locked, locked exactly when
// its milestone is above the balance, with unlocked rewards never claimed.
func validateMilestoneProgress(path string, v any) []string {
	pr, probs := checkObject(path, v, progressFields, legacyProgressKeys)
	if pr == nil || len(probs) > 0 {
		return probs
	}
	if pp := validateMilestoneProgram(path+".program", pr["program"]); len(pp) > 0 {
		return append(probs, pp...)
	}
	if pr["username_id"].(string) == "" {
		probs = append(probs, path+".username_id: empty")
	}
	balance := intOf(pr["point_balance"])
	if balance < 0 {
		probs = append(probs, path+".point_balance: negative")
	}

	program := pr["program"].(map[string]any)
	var milestones []progMilestone
	byID := map[int64]progMilestone{}
	rewards := map[int64]map[string]any{} // reward id -> reward
	rewardThreshold := map[int64]int64{}
	for _, m := range program["milestones"].([]any) {
		mo := m.(map[string]any)
		pm := progMilestone{intOf(mo["id"]), intOf(mo["point_threshold"])}
		milestones = append(milestones, pm)
		byID[pm.id] = pm
		for _, r := range mo["rewards"].([]any) {
			ro := r.(map[string]any)
			rewards[intOf(ro["id"])] = ro
			rewardThreshold[intOf(ro["id"])] = pm.threshold
		}
	}

	// next_milestone and points_to_next_milestone.
	var wantNext *progMilestone
	for i := range milestones {
		if milestones[i].threshold > balance {
			wantNext = &milestones[i]
			break
		}
	}
	next, toNext := pr["next_milestone"], pr["points_to_next_milestone"]
	switch {
	case wantNext == nil && next != nil:
		probs = append(probs, path+".next_milestone: set, but no milestone is above point_balance")
	case wantNext != nil && next == nil:
		probs = append(probs, fmt.Sprintf("%s.next_milestone: null, but milestone %d is above point_balance", path, wantNext.id))
	case wantNext != nil:
		if mp := validateMilestone(path+".next_milestone", next); len(mp) > 0 {
			probs = append(probs, mp...)
		} else if id := intOf(next.(map[string]any)["id"]); id != wantNext.id {
			probs = append(probs, fmt.Sprintf("%s.next_milestone: id %d, want %d (lowest milestone above point_balance)", path, id, wantNext.id))
		}
	}
	switch {
	case (next == nil) != (toNext == nil):
		probs = append(probs, fmt.Sprintf("%s.points_to_next_milestone: must be null exactly when next_milestone is null (got %v)", path, toNext))
	case wantNext != nil && toNext != nil && intOf(toNext) != wantNext.threshold-balance:
		probs = append(probs, fmt.Sprintf("%s.points_to_next_milestone: %v, want %d", path, toNext, wantNext.threshold-balance))
	}

	// current_milestone.
	if cur := pr["current_milestone"]; cur != nil {
		if mp := validateMilestone(path+".current_milestone", cur); len(mp) > 0 {
			probs = append(probs, mp...)
		} else {
			id := intOf(cur.(map[string]any)["id"])
			if pm, ok := byID[id]; !ok {
				probs = append(probs, fmt.Sprintf("%s.current_milestone: id %d is not in program.milestones", path, id))
			} else if pm.threshold > balance {
				probs = append(probs, fmt.Sprintf("%s.current_milestone: threshold %d is above point_balance %d", path, pm.threshold, balance))
			}
		}
	}

	// Reward partition.
	placed := map[int64]string{}
	for _, bucket := range []string{"available_rewards", "claimed_rewards", "locked_rewards"} {
		for i, r := range pr[bucket].([]any) {
			rp := fmt.Sprintf("%s.%s[%d]", path, bucket, i)
			if rprobs := validateMilestoneReward(rp, r, nil); len(rprobs) > 0 {
				probs = append(probs, rprobs...)
				continue
			}
			ro := r.(map[string]any)
			id := intOf(ro["id"])
			want, ok := rewards[id]
			if !ok {
				probs = append(probs, fmt.Sprintf("%s: reward %d is not in program.milestones", rp, id))
				continue
			}
			if prev, dup := placed[id]; dup {
				probs = append(probs, fmt.Sprintf("%s: reward %d is also in %s", rp, id, prev))
				continue
			}
			placed[id] = bucket
			for _, f := range rewardFields {
				if fmt.Sprint(ro[f.name]) != fmt.Sprint(want[f.name]) {
					probs = append(probs, fmt.Sprintf("%s.%s: %v, but the program lists %v", rp, f.name, ro[f.name], want[f.name]))
				}
			}
			locked := rewardThreshold[id] > balance
			if locked != (bucket == "locked_rewards") {
				probs = append(probs, fmt.Sprintf("%s: reward %d (threshold %d, balance %d) belongs in %s", rp, id, rewardThreshold[id], balance, map[bool]string{true: "locked_rewards", false: "available_rewards or claimed_rewards"}[locked]))
			}
			if bucket == "claimed_rewards" && ro["type"] == "unlocked" {
				probs = append(probs, fmt.Sprintf("%s: unlocked rewards are never claimed", rp))
			}
		}
	}
	var missing []string
	for id := range rewards {
		if _, ok := placed[id]; !ok {
			missing = append(missing, fmt.Sprint(id))
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		probs = append(probs, fmt.Sprintf("%s: program rewards in no bucket: %s", path, strings.Join(missing, ", ")))
	}
	return probs
}

// validateMilestoneProgressResponse checks the whole body: {"data": null} or
// {"data": MilestoneProgress}, with no other top-level keys.
func validateMilestoneProgressResponse(body []byte) (hasProgram bool, probs []string) {
	v, err := decodeJSON(body)
	if err != nil {
		return false, []string{"body is not JSON: " + err.Error()}
	}
	env, probs := checkObject("body", v, []field{{"data", kObj, true, nil}}, nil)
	if env == nil || len(probs) > 0 {
		return false, probs
	}
	if env["data"] == nil {
		return false, nil
	}
	return true, validateMilestoneProgress("data", env["data"])
}

// validateMilestoneProgramResponse checks {"data": MilestoneProgram}.
func validateMilestoneProgramResponse(body []byte) []string {
	v, err := decodeJSON(body)
	if err != nil {
		return []string{"body is not JSON: " + err.Error()}
	}
	env, probs := checkObject("body", v, []field{{"data", kObj, false, nil}}, nil)
	if env == nil || len(probs) > 0 {
		return probs
	}
	return validateMilestoneProgram("data", env["data"])
}

// validateBasketMilestoneSummary checks a BasketMilestoneSummary.
func validateBasketMilestoneSummary(path string, v any) []string {
	s, probs := checkObject(path, v, summaryFields, nil)
	if s == nil || len(probs) > 0 {
		return probs
	}
	if intOf(s["point_balance"]) < 0 {
		probs = append(probs, path+".point_balance: negative")
	}
	next, toNext := s["next_milestone_id"], s["points_to_next_milestone"]
	if (next == nil) != (toNext == nil) {
		probs = append(probs, fmt.Sprintf("%s.points_to_next_milestone: must be null exactly when next_milestone_id is null (got %v)", path, toNext))
	} else if toNext != nil && intOf(toNext) <= 0 {
		// The next milestone is strictly above the balance, so the gap is at least 1.
		probs = append(probs, fmt.Sprintf("%s.points_to_next_milestone: %v, want > 0", path, toNext))
	}
	return probs
}

// validatePackageMilestoneFields checks the Milestones fields on a Package:
// milestone_status null or locked|available|claimed; vip_status (deprecated) equal
// to milestone_status; both present on standard (pkg_) packages and absent on
// dynamic (dyn_) and external (ext_) ones; purchasable a boolean when present.
func validatePackageMilestoneFields(path string, pkg map[string]any) []string {
	var probs []string
	status, hasStatus := pkg["milestone_status"]
	_, hasVip := pkg["vip_status"]
	ident, _ := pkg["ident"].(string)
	switch {
	case strings.HasPrefix(ident, "pkg_") && (!hasStatus || !hasVip):
		probs = append(probs, fmt.Sprintf("%s: standard package %s must have milestone_status and vip_status", path, ident))
	case (strings.HasPrefix(ident, "dyn_") || strings.HasPrefix(ident, "ext_")) && (hasStatus || hasVip):
		probs = append(probs, fmt.Sprintf("%s: %s package must not have milestone_status or vip_status", path, ident[:3]))
	}
	if hasStatus && status != nil {
		s, ok := status.(string)
		if !ok || !contains([]string{"locked", "available", "claimed"}, s) {
			probs = append(probs, fmt.Sprintf("%s.milestone_status: %v not in [locked available claimed null]", path, status))
		}
	}
	if vip, hasVip := pkg["vip_status"]; hasVip {
		if !hasStatus {
			probs = append(probs, path+".vip_status: present without milestone_status")
		} else if fmt.Sprint(vip) != fmt.Sprint(status) {
			probs = append(probs, fmt.Sprintf("%s.vip_status: %v, want milestone_status %v", path, vip, status))
		}
	}
	if p, ok := pkg["purchasable"]; ok {
		if _, isBool := p.(bool); !isBool {
			probs = append(probs, fmt.Sprintf("%s.purchasable: %v is not a boolean", path, p))
		}
	}
	return probs
}
