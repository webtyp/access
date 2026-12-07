---
PLAN: "feat: access demo as seed.Demo, last crud tests, translations"
---

> Read AGENTS.md at the repo root before any change.
> Pending work moved here when ARCHITECTURE_MASTER_PLAN closed (2026-12-07). The crud migration (part 1) is in the code;
> its old plan files were deleted because the sign-in screens and `access.Infra` moved to `auth` modes and `appkit` (D68, D75, D77).

## What is left

| # | Work | Done when |
|---|---|---|
| 1 | The demo is `seed.Demo() (view.Demo, error)` (ARCHITECTURE D15); delete the hand-written `web/browser/main.go` (it carries `//go:build wasm`, forbidden by BUILD_DESTINATIONS D34) | `test ! -e web` and the `webtyp` daemon opens the demo |
| 2 | Tests still missing from the migration: `TestRole_BatchRejected` (two roles in one request → `crud.ErrBatchNotAtomic`), `TestPerson_ReadOnly` (create on `access_person` → unknown operation), `TestPeople_ResourceIsPerson` (`model.ResourceOf(&access.PersonModel)` is `access_person`), `TestDemo_Valid` (`seed.Demo()` → no error) | rows in `docs/TESTS.md`, `gotest` ✅ |
| 3 | `langc sync .`: 12 keys untranslated in zh, hi, ar, pt, fr, de, ru | 0 untranslated, 0 reuse warnings |
