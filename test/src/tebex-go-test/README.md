# Tebex Test Functions (Golang)

This is an implementation of Headless API's client operations in Golang using the SDKs from the OpenAPI generator. 

Two tests are included, `coverage_test` which ensures all operations in the OpenAPI schema have an associated test, and `e2e_test` which tests all API endpoints end-to-end against the production API.

## Configuration

The live tests read `e2e_config.json`, which holds the store's credentials and is git-ignored. Copy `e2e_config.example.json` to `e2e_config.json` and fill in the webstore's public token (as `auth.username` and `variables.token`) and private key (`auth.password`). Never commit the real file.

## Requirements and traceability

`requirements.go` is the requirements registry (e.g. `IDENT_001`). Tests tag what they cover with `covers(t, "IDENT_001")`. `TestTraceability` (static, runs under `-short`) fails on any requirement without a test or any tag without a requirement. Set `E2E_TRACE_OUT=traceability_matrix.md` to write the matrix (git-ignored).

`dynamic_package_test.go` covers createDynamicPackage (DYNPKG_001–002). It needs the `dynamicCategoryId` config variable to be a category of type `dynamic`.

`ident_test.go` holds the live package ident tests (IDENT_001–IDENT_009). Accepted constraint: IDENT_009 (external packages) skips when the store has no external package.

`milestones_test.go` covers getMilestoneProgram and getMilestoneProgress (MILESTONE_001–009); the validators are in `milestones.go`. MILESTONE_001–004 check the spec and run the validators against the spec's examples and single-field mutations of them, so they run under `-short`. Accepted constraints:
- The live tests call the gen SDK (`GetMilestoneProgram`, `GetMilestoneProgress`), and a 200 must decode into its response model. The hand validators in `milestones.go` also check undocumented keys, enums and the rules between fields, which the generated models don't.
- These operations are in the registry but not in `e2e_config.json`'s order: their status depends on store state.
- Whether the live tests see an active program depends on the test store; the suite can't create one.
- MILESTONE_007 needs an authenticated basket: set the `milestonesUsernameId` config variable to a platform ID for the store's game type (the account must allow basket username overrides). It skips otherwise.
- The 400 (basket from another webstore) response needs a second store and is not tested live.
