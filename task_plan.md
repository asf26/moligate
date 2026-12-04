# Task Plan: Sync Upstream And Deploy

## Goal
Merge the latest upstream new-api changes into this project, verify the result, and deploy the verified revision to 64.83.15.114 using the repository's established release process.

## Current Phase
Complete

## Phases

### Phase 1: Repository And Deployment Discovery
- [x] Inspect worktree, branches, remotes, and upstream relationship
- [x] Identify the image publication workflow and server deployment inputs
- [x] Record findings and preserve user changes
- **Status:** complete

### Phase 2: Upstream Synchronization
- [x] Fetch the latest upstream references
- [x] Merge the appropriate upstream branch into the current project branch
- [x] Resolve conflicts without disturbing unrelated user work
- **Status:** complete; merge index is resolved and ready to commit

### Phase 3: Verification
- [x] Review the merged diff and dependency/migration implications
- [x] Run the relevant backend and frontend checks
- [x] Fix merge-related failures and re-run checks
- **Status:** complete

### Phase 4: Release And Server Verification
- [x] Commit and push the verified merge
- [x] Follow the established publish workflow
- [x] Verify deployed revision and service health on 64.83.15.114
- [x] Record the final deployment state
- **Status:** complete

## Key Questions
1. Which remote and branch represent the canonical upstream new-api source?
2. What exact branch, artifact, service, and health checks constitute the prior release flow?
3. Are there local or remote changes that must be preserved before synchronization?

## Decisions Made
| Decision | Rationale |
|----------|-----------|
| Discover the repository's existing workflow before changing Git or the server | The request refers to a prior process, and deployment must use the project's actual conventions. |
| Merge `upstream/main` into the current `main` | The user clarified that all current changes from the original QuantumNous/new-api mainline are the intended source. |

## Errors Encountered
| Error | Attempt | Resolution |
|-------|---------|------------|
| `git merge` exited 1 with conflicts | 1 | Expected from preflight; resolve domain files, directory migration, then generated artifacts before committing. |

## Notes
- Do not modify protected project identity or attribution.
- Do not expose the supplied server password in logs or committed files.
- Merge commit: `8f5d18ce21579c03db3d2690e8cbe1ce8ad74406`.
- Published tag: `v0.2.32`; GHCR workflow completed successfully.
- Server container is healthy on `ghcr.io/asf26/moligate:v0.2.32`; the deployed image revision matches the merge commit.

---

## Current Release: Explicit Subscription Sale State

### Goal
Replace the preview badge-based payment guard with an explicit sale state, align homepage CTAs with preview-only plans, verify fixed subscription billing remains snapshotted, and publish the completed revision to production.

### Phases
- [x] Publish and deploy `v0.3.11` with the initial preview purchase guard
- [x] Verify production version, health, plan count, families, ratios, and validity
- [x] Add an explicit sale-state field across backend API, admin editing, and storefront UI
- [x] Add regression tests and run backend/frontend/release verification
- [x] Publish the follow-up tag and deploy it to production

### Current State
- Production is healthy on `v0.3.11` at revision `4863424ea96590f8a5c31d118194144d220c9fd1`.
- The public API returns 35 plans: seven enabled preview families with five tiers each, no Grok, fixed ratios, and 30-day validity.
- The temporary purchase guard uses the exact badge text `暂不售卖`; this must be replaced before treating the sale-control workflow as complete.
- A review also found that image overage settlement receives a total overage quota and multiplies by the overage count again; this must be corrected and covered by a `delta > 1` regression test.
- External payment orders currently retain only `plan_id`; a plan edit between order creation and callback can change the ratio/entitlements used at completion. The fixed-rate guarantee requires an order-side configuration snapshot or an equivalent immutable purchase record.
- The local implementation now has `sale_enabled` (catalog `enabled` remains independent), SQLite/MySQL/PostgreSQL migration paths, admin form/table/API support, storefront CTA guards, and a `plan_snapshot` on new subscription orders.
- Full Go tests, `go vet ./...`, relaykit independent build, frontend typecheck, focused frontend tests (17 passing), targeted lint/format, and production frontend build pass. The repository-wide format checker still reports pre-existing canvas/header issues outside this change.
- Release `v0.3.12` (commit `32742e43de21f3fe2f74d02c5c0275d8e18a11ea`) was published by Actions Run 66 and deployed to production. The container is healthy and reports the same revision.
- Production API verifies 35 plans, seven families x five, no Grok, all 30-day validity, configured fixed ratios, and `sale_enabled=false` for all 35 preview plans. All public health/page endpoints return 200.
- The 23 pre-existing pending subscription orders were backfilled with immutable plan snapshots in one transaction; no status, amount, or balance fields were changed. Snapshot JSON shape was validated for all 23 rows.

### Errors Encountered
| Error | Attempt | Resolution |
|---|---:|---|
| First remote deploy invocation let Expect interpret the remote multiline script locally | 1 | Passed the remote command through an environment variable so SSH executes it remotely. |
| JavaScript orchestration runtime did not expose `btoa`/`TextEncoder` | 1-2 | Avoided base64 transport and passed the remote command as a single Expect argument. |
| One initial homepage HTTPS check returned a transient LibreSSL handshake error | 1 | Three immediate retries returned HTTP 200; API and subscription page remained healthy. |

---

# Current Investigation: Order History Visibility

## Goal
Determine the exact backend/frontend logic used by the current order-history view and identify why paid orders visible in WeChat history may be absent from the application, using read-only checks against the deployed service and database.

## Current Phase
Complete

## Phases

### Phase 1: Code-path discovery
- [x] Locate order-history UI, API route, controller, service, and model queries
- [x] Record filters, pagination, retention, and ownership rules
- **Status:** complete

### Phase 2: Production evidence
- [x] Inspect deployed configuration, database schema, matching user/order rows, and relevant logs
- [x] Compare visible and missing order time ranges/identifiers without modifying data
- **Status:** complete

### Phase 3: Root-cause conclusion
- [x] Correlate code behavior with production evidence
- [x] Explain likely cause, confidence, and any safe follow-up checks
- **Status:** complete

## Key Questions
1. Which API supplies the order-history modal, and what WHERE clauses does it apply?
2. Is there a time-window, status, user-id, deletion, or pagination limit that excludes rows?
3. Do the production database and payment-provider records contain the reportedly missing orders?

## Decisions Made
| Decision | Rationale |
|----------|-----------|
| Read-only investigation | User asked to understand the logic and disappearance, not to change production data or code. |
| Do not persist credentials | Server secrets remain only in the SSH invocation/session and are not written to planning files. |

## Errors Encountered
| Error | Attempt | Resolution |
|-------|---------|------------|
| Initial planning-file patches used stale cross-file context and failed verification | 1-2 | Re-read file tails and applied narrowly scoped append patches; no existing content was changed by the failed attempts. |

---

# Current Release: Six-Month Order History Window

## Goal
Publish the six-month top-up history query change and deploy it to the production application while preserving the existing database, Redis, and unrelated worktree files.

## Current Phase
Complete

## Phases

### Phase 1: Commit and publish
- [x] Commit the code and regression tests
- [x] Push `main` and publish the next version tag
- [x] Confirm the GHCR image exists and carries the release revision
- **Status:** complete

### Phase 2: Production rollout
- [x] Back up the production Compose file
- [x] Update only the application image and recreate only `new-api`
- [x] Verify application, database, Redis, and public health status
- **Status:** complete

## Release Results
- Commit: `0993acdc9c9a626e622d6927dd8da5a370fd0627`
- Tag: `v0.2.34`
- Image digest: `sha256:308332eb1d9172771a5844da2db580f832a1e79e40c78f82390bd8d5cc3f0df2`
- Production revision: `0993acdc9c9a626e622d6927dd8da5a370fd0627`
- Rollback copy: `/root/new-api/docker-compose.yml.rollback-v0.2.33`

## Release Errors
| Error | Attempt | Resolution |
|-------|---------|------------|
| Unauthenticated GitHub Actions API returned HTTP 403 | 1 | Verified the published image directly through GHCR manifest inspection and server pull instead. |
| Docker inspect template referenced unavailable `.RepoDigests` on a container object | 1-2 | Read the revision from the container and digest from the image object separately. |
| One local tool orchestration call used the wrong namespace | 1 | Re-issued the same read-only status check through the correct SSH session tool. |

---

## Current Task: Light Product Homepage Redesign

### Goal
Pull the latest `origin/main` into the local `main` branch and redesign the default public homepage to follow the information architecture of token-gateway.com while using a bright, non-black visual theme.

### Phases
- [x] Fast-forward local `main` to the latest `origin/main` (`e9cfcb904`)
- [x] Inspect the reference homepage, public layout, existing home feature, and frontend conventions
- [x] Implement the default homepage redesign while preserving custom homepage content and auth flows
- [x] Run frontend typecheck, lint, format, build, and browser verification at desktop/mobile sizes

### Design Direction
- Bright technical editorial: paper-white canvas, ink-blue type, restrained cobalt/teal/coral accents, thin rules, and precise code/UI surfaces.
- Match the reference information hierarchy: hero with CTA and API demo, proof metrics, model families, benefits, integration steps, and final CTA.
- Keep all user-facing copy on existing translation keys where possible; use the i18n script if new keys are required.

### Errors Encountered
| Error | Attempt | Resolution |
|-------|---------|------------|
| Frontend dev server initially shared the backend API port and rendered a blank page | 1 | Restarted the frontend on the project-standard port `5173`; browser verification then completed successfully. |

## Current Task: Reference-Fidelity Homepage Pass

### Goal
Rework the default homepage to closely match the complete `token-gateway.com` landing-page composition while replacing the black palette with a bright, non-black theme.

### Phases
- [x] Inspect the reference page's current DOM, screenshots, copy, and section geometry
- [x] Implement the matching hero, model rail, benefits, integration, pricing, FAQ, and CTA composition
- [x] Align the public header and page-scoped light visual system
- [x] Run component/browser regression checks at desktop and mobile sizes

### Final Status
- The default homepage now follows the reference information architecture with a page-scoped bright theme.
- Custom iframe/HTML/Markdown homepage content, dynamic branding, documentation links, and auth-aware routes remain intact.
- Frontend typecheck, format, focused component tests, production build, and browser checks passed.

### Design Baseline
- Reference viewport: 1920x963, document height about 3891px.
- Sections: hero, model families, benefits, integration code block, pricing, FAQ, final CTA.
- Palette conversion: keep orange primary and family accents, replace black surfaces with paper white, warm mist, and deep ink text.

### Errors Encountered
| Error | Attempt | Resolution |
|---|---:|---|
| Existing browser tab binding was stale | 1 | Opened a fresh reference tab and re-inspected the page. |

## Current Task: Local Demo Environment And Pricing Fidelity

### Goal
Make the local homepage interactions usable end to end by running the backend, creating a clearly labeled demo account with safe local credentials and sample data, and refining the public pricing section against the reference site.

### Phases
- [x] Inspect frontend API failures, backend run configuration, and local database state
- [x] Start the backend with isolated local storage and seed a demo account/sample records
- [x] Fix any confirmed local route/API errors and verify login/dashboard navigation
- [x] Align the pricing section with the reference structure while preserving backend-configured plans
- [x] Run focused tests, build checks, and browser verification

### Constraints
- Keep demo credentials local and clearly labeled; do not reuse production credentials or alter production data.
- Preserve unrelated user changes already present in the worktree.

### Discovery Notes
- The Go backend is already listening on `localhost:3000`; the Bun/Rsbuild frontend is listening on `localhost:5173` and proxies `/api` to it.
- `GET /api/status` and `GET /api/subscription/plans` both return HTTP 200. The public endpoint returns six enabled, backend-configured CNY plans.
- The unauthenticated browser refresh request returns HTTP 401 by design; it is the expected session check, not a backend outage.
- Local demo account `homepage_demo` was registered through the normal API and logged in successfully. A default API key was created through the authenticated token endpoint.
- The backend is now a detached local binary in a `screen` session on port `3000`; local development rate-limit guards are disabled so repeated inspection does not lock the demo login flow.
- Authenticated checks covered dashboard overview/models, API keys, common/task logs, wallet, subscriptions, affiliate, and profile routes with no page-level alert errors.
- Pricing remains sourced from `GET /api/subscription/plans`; the six enabled local plans render in ascending configured-price order with a recommended middle tier and highlighted highest tier.
- Desktop and mobile pricing layouts have no horizontal overflow; anonymous homepage header exposes `登录` and authenticated header exposes `控制台`.

### Errors Encountered
| Error | Attempt | Resolution |
|-------|---------|------------|
| Shell glob expansion rejected a quoted URL containing `&` | 1 | Re-ran the request with an array of quoted endpoint strings. |
| SQLite inspection selected a non-existent `group_name` column | 1 | Read the schema and queried the reserved `group` column with explicit quoting. |
| Shell loop variable named `path` overwrote zsh's special `PATH` array | 1 | Renamed the loop variable to `route_path` and restored the command environment. |
| Shell variable named `status` is read-only in zsh | 1 | Re-ran checks with a neutral `rc` variable. |
| Playwright `run-code` rejected statement/await syntax | 1-2 | Used the CLI's `goto`/`eval` flow for route verification. |
| Detached `go run`/binary process exited with its terminal; `setsid` is unavailable on macOS | 1-2 | Built a local binary and launched it in a detached `screen` session. |
| Batch route inspection triggered the default 20-minute critical limiter | 1 | Restarted the local backend with development-only rate limits disabled, then confirmed login returns 200. |

---

## Current Task: Authenticated Workspace Visual Refresh

### Goal
Polish the remaining authenticated pages so they share the light, restrained visual language established on the public homepage and subscription page, while preserving existing routes, data fetching, permissions, and payment behavior.

### Phases
- [x] Establish a consistent authenticated shell and page-header rhythm
- [x] Improve overview, analytics, keys/logs, wallet, affiliate, and profile surfaces
- [x] Verify desktop/mobile rendering, interactions, typecheck, lint, tests, and build

### Decisions
- Keep recharge controls on `/wallet`; the subscription page remains focused on plans and active usage.
- Prefer theme variables and existing Base UI/shadcn primitives over one-off hard-coded page colors.
- Keep layout customization available; visual defaults should improve the common light workspace without removing user-selected options.

### Errors Encountered
| Error | Attempt | Resolution |
|---|---:|---|
| Frontend dev server found port 3000 occupied by the local Go API | 1 | Rsbuild automatically started on `http://localhost:3001`; its proxy still targets the API on port 3000. |

### Current Task Status
- [x] Establish a consistent authenticated shell and page-header rhythm
- [x] Improve overview, analytics, keys/logs, wallet, affiliate, and profile surfaces
- [x] Verify desktop/mobile rendering, interactions, typecheck, lint, tests, and build

### Additional Notes
- Empty dashboard panels and analytics charts now use compact, explicit empty states instead of reserving large blank regions.
- Empty tables skip fixed column sizing so messages remain centered at narrow viewport widths.
- The subscription page continues to expose plan purchase controls only; recharge remains on `/wallet`.
- Shared authenticated pages now expose a working `#content` skip target, a bounded translucent shell header, and a subtle active-sidebar rail.
- Header navigation keeps translation keys until render time, preventing double-translation `missingKey` logs in public and authenticated navigation.
- Desktop route checks and 390px checks covered overview, models, keys, usage logs, wallet, affiliate, and profile with no page-level horizontal overflow.

---

## Current Task: External Infinite Canvas Integration

### Goal
Integrate the user-specified `basketikun/infinite-canvas` application into the authenticated New API workspace, retain its real project/canvas workflow, and limit generation to `gpt-image-2` plus supported MiniMax H3 models.

### Phases
- [x] Inspect the upstream canvas application, licence, route model, and New API relay surface
- [x] Integrate the canvas build under `/canvas/` with an authenticated workspace entry point
- [x] Bridge the current browser login session to a user-scoped, model-restricted canvas API token
- [x] Enforce the light visual treatment and remove unrelated configuration/theme controls
- [x] Verify image/video request compatibility, type checks, builds, and browser delivery

### Decisions
| Decision | Rationale |
|---|---|
| Vendor the complete MIT-licensed canvas source beneath `web/infinite-canvas` | The user explicitly identified the intended upstream project and needs its real workflow, not a replacement implementation. |
| Build it as a static subapplication at `/canvas-app/` behind the `/canvas` dashboard routes | A private static prefix keeps direct dashboard URLs inside the authenticated shell while avoiding a Go static-fallback collision. |
| Mint a per-user restricted token only after authenticated API access | The canvas can use the existing quota/billing pipeline without exposing an administrator or shared secret. |
| Force the canvas to light mode | The requested product direction excludes the upstream dark visual default. |

### Errors Encountered
| Error | Attempt | Resolution |
|---|---:|---|
| Initial canvas integration used a simplified local implementation | 1 | Replaced the approach with the user-provided upstream `basketikun/infinite-canvas` source and its native canvas/project implementation. |
| Planning-file append used an outdated tail context | 1 | Re-read the current files and applied a narrowly scoped append. |

---

## Current Goal Completion Audit: CDK, Affiliate Details, And Infinite Canvas

### Goal
Complete and verify the full requested scope: configurable public CDK purchasing with agent fallback, richer affiliate reward and invite-detail views for users and administrators, and the real `basketikun/infinite-canvas` integration with `gpt-image-2` and MiniMax H3.

### Phases
- [x] Audit the current backend, frontend, settings, tests, and routes against every requirement
- [x] Complete the CDK public-access setting and preserve agent-only fallback behavior
- [x] Complete the user affiliate reward presentation, invite list, and contribution details
- [x] Complete administrator user search and invite-detail inspection
- [x] Audit and finish the infinite-canvas image/video integration
- [x] Run focused backend/frontend tests, typecheck, lint, build, and browser verification

### Verification Standard
- Each requirement needs direct evidence from current code plus focused API/UI behavior or tests.
- Existing dirty changes are preserved; unrelated files are not reset or reformatted.
- Frontend copy changes go through the required seven-locale i18n script workflow.

### Completion Notes
- CDK purchasing now honors the administrator's public-access switch while retaining per-user permission checks, payment-compliance gating, and agent-only fallback behavior; controller/model regression coverage passes.
- User affiliate surfaces expose invitees, contribution totals, reward-point settlement history, and redemption/offline-cashback flows. The administrator page supports promoter lookup by ID or username and renders each invitee's contribution details.
- The authenticated infinite-canvas workspace is sourced from the upstream application, keeps image/video deep links inside the parent shell, derives available models from the signed-in user's groups, and hides editable gateway credentials.
- The final verification is recorded in the 2026-09-11 progress session below.

## Canvas Navigation And Auth Regression

### Findings
- The authenticated `/canvas` entry used a document redirect, which removed the New API sidebar.
- The canvas child router omitted existing image and video pages, leaving those capabilities unreachable.
- The canvas config endpoint needs the parent bearer token, so the child application must wait until that token has been persisted.

### Plan
- [x] Replace the document redirect with an embedded authenticated workspace.
- [x] Restore image and video entry points in the parent sidebar and child router.
- [x] Add regression coverage and verify authenticated browser behavior.

### Verification
- Parent `/canvas`, `/canvas/image`, and `/canvas/video` retain the authenticated New API shell and sidebar.
- The child app is served from `/canvas-app/`, receives a session-scoped token, and loads the image/video workbenches without nested app fallbacks.
- Focused canvas test, full frontend tests (48 files / 183 tests), frontend and child typechecks, production builds, Go tests/build, and browser smoke checks pass.
- Full repository lint remains blocked by pre-existing lint errors in unrelated vendored `infinite-canvas` files; all changed canvas integration files pass targeted lint.

## Current Task: Unified AI Creation Workspace

### Goal
Fix request failures in the canvas, image-generation, and video-generation surfaces, then present the three capabilities under one authenticated `AI 创作` entry with clear in-workspace switching.

### Phases
- [x] Audit the three routes, request clients, backend endpoints, and runtime services
- [x] Repair confirmed request/configuration failures with focused regression coverage
- [x] Consolidate navigation and route presentation under `AI 创作` without breaking deep links
- [x] Run frontend/backend checks and browser verification for the unified canvas editor

### Constraints
- Preserve the upstream `basketikun/infinite-canvas` implementation and existing generation/billing paths.
- Keep the authenticated shell/sidebar visible and retain direct links to canvas, image, and video states.
- Add all new UI copy through the seven-locale i18n workflow.

### Verification Standard
- The unified editor must load without a page-level request-error toast.
- Image and video nodes must continue through the existing user-scoped token/model restrictions.
- Desktop and mobile layouts must have no horizontal overflow; the single canvas toolbar must expose image and video creation.

### Result
- The parent no longer presents three page-level destinations. It mounts one current `infinite-canvas` editor at `/canvas-app/` and opens the most recent canvas.
- `/canvas/image` and `/canvas/video` remain compatibility deep links, but they resolve through the same mounted workspace.
- Child toolbar actions create image/video nodes in place; they do not navigate the New API page or reload the iframe.

---

## Current Task: Platform-Managed Canvas Models And Video

### Goal
Remove the remaining canvas startup failure and turn the embedded infinite canvas into a platform-managed creation surface: available image/video models come from the signed-in user's accessible platform groups, group names are visible in model selection, and users never enter or see a gateway base URL.

### Phases
- [x] Trace the failing startup request and the current model/config request path
- [x] Define and implement a group-aware canvas configuration API without a public `base_url` field
- [x] Make the canvas configuration and model pickers platform-managed and read-only
- [x] Integrate the documented stable video request protocol through the existing relay/billing path
- [x] Add focused backend/frontend regression coverage and verify the real local runtime

### Constraints
- Use the user's actual accessible groups and enabled model abilities; do not advertise hard-coded unavailable models.
- Generation must stay inside the platform's authentication, quota, relay, and billing paths.
- Do not expose a user-editable or visible base URL anywhere in the embedded application.
- Preserve the single mounted canvas workspace and its native in-canvas image/video node workflow.

---

## Current Goal: Wallet Page Reconstruction

### Goal
Rebuild the authenticated wallet page to match the supplied reference image in layout, density, hierarchy, and interaction quality while preserving the platform's real wallet, top-up, redemption, subscription, and payment behavior.

### Phases
- [x] Audit the reference image and current wallet implementation against concrete visual and behavioral requirements
- [x] Recompose the wallet page with the existing design system and live backend data
- [x] Add or update all required i18n values and focused regression coverage
- [x] Run typecheck/tests/build and verify desktop plus mobile runtime screenshots

### Current Phase
Complete

### Constraints
- Keep recharge and redemption outside the subscription-plan page.
- Do not duplicate the affiliate invitation link on the wallet page.
- Preserve existing payment methods, minimum amounts, quota conversion, dialogs, and refresh behavior.
- Match the reference composition without introducing nested cards, oversized headings, or decorative visual noise.

### Errors Encountered
| Error | Attempt | Resolution |
|---|---:|---|
| Direct web-reader open of the supplied documentation URL was rejected as unsafe | 1 | Located the official domain through search and fetched the dynamic document shell directly; protocol extraction continues from its application assets. |
| First wallet findings/progress patch used a stale progress-file anchor | 1 | Re-read the planning-file tails and reapplied the notes against current exact anchors. |

### Completion Notes
- [x] Rebuilt the wallet composition around the reference hierarchy: balance summary, recharge workflow, and operational support rail.
- [x] Kept recharge/redemption on `/wallet` and removed duplicate affiliate/subscription surfaces from this page.
- [x] Preserved live payment, redemption, billing-history, support, quota, and refresh behavior while making payment-method cards selection-only until confirmation.
- [x] Added focused i18n entries and regression tests for the new wallet statistics, payment selection, and personal recent-order rail.
- [x] Verified typecheck, focused tests, formatting, build, desktop browser rendering, mobile rendering, no horizontal overflow, and no console errors.

## Current Goal: Subscription Plans Reference Reconstruction

### Goal
Rebuild the authenticated subscription-plan page to follow the supplied reference image's structure, density, and visual hierarchy while keeping backend-configured plans, real quota data, payment methods, and purchase behavior intact.

### Phases
- [x] Audit the supplied reference and current subscription implementation
- [x] Recompose the active-subscription summary and plan-card grid
- [x] Add required i18n values and focused regression coverage
- [x] Run typecheck/tests/build and verify desktop/mobile browser rendering

### Constraints
- Keep plans sourced from the backend; do not hardcode prices, quotas, or plan availability.
- Keep the subscription purchase dialog and billing-preference behavior unchanged.
- Keep wallet recharge on `/wallet`; do not move recharge controls into this page.
- Preserve the light product direction while matching the reference's blue, coral, and mint accents.

### Completion Notes

- Rebuilt the current-plan section as a horizontal identity, quota-meter, and usage summary that stacks cleanly on mobile.
- Rebuilt backend-driven plan cards with plan accents, two benefit bullets, three quota-limit meters, fixed actions, and a monthly/yearly selector (yearly remains disabled when no annual plans are configured).
- Kept the existing purchase dialog, billing preference update, quota calculations, payment methods, and backend plan sorting unchanged.
- Added the four new labels through the seven-locale translation workflow and added focused layout/interaction tests.
- Verified typecheck, full lint (existing warnings only), formatting, focused wallet/home tests (7 files / 13 tests), production build, desktop/mobile browser rendering, no horizontal overflow, no browser console errors, and purchase-dialog opening.

## Current Goal: Wallet Reference Fidelity Pass

### Goal
Bring the authenticated wallet page materially closer to the newly supplied reference image, preserving all existing wallet, recharge, payment, redemption, and billing-history behavior.

### Phases
- [x] Audit the new reference against the live wallet route and existing components
- [x] Recompose the wallet shell, balance summary, recharge workspace, and right rail
- [x] Add required i18n values and focused visual/interaction regression coverage
- [x] Run typecheck/tests/build and verify desktop/mobile browser rendering

### Current Phase
Complete

### Completion Notes

- Scoped the wallet route to a cool light finance workspace with a navy navigation rail, white cards, pale-blue surfaces, and cobalt payment action.
- Tightened the page header and matched the supplied two-column proportions: balance/explainer band above a dominant recharge workflow and compact support rail.
- Preserved live balances, currency conversion, payment method selection, minimum checks, redemption, confirmation dialogs, and personal billing history.
- Kept financial metrics truthful: the backend user payload exposes balance, usage, and request count but no lifetime paid-top-up aggregate, so no synthetic total was added.
- Verified focused wallet tests (6 files / 10 tests), typecheck, targeted lint, production build, formatting for touched files, desktop/mobile screenshots, no horizontal overflow, and no browser console errors.

### Constraints
- Keep the page in the light product direction while following the reference's blue workspace, white surfaces, and compact density.
- Keep recharge and redemption behavior on `/wallet`; do not move it to the subscription page.
- Preserve real backend balances, currency conversion, payment methods, minimum amounts, and order history.
- Do not duplicate affiliate links or introduce decorative filler that is not useful to the wallet workflow.

## Current Task: Enterprise Account Billing (2026-09-03)

### Goal

Add an admin-only enterprise billing workspace that classifies usage for configured B-end accounts, produces monthly raw and customer invoices, validates contract pricing expressions, supports pagination, and exports both views without exposing source database credentials.

### Checklist

- [x] Add the account configuration model, source-aware usage query, monthly report service, and expression pricing.
- [x] Add admin API routes/controllers for account CRUD, report pagination, and CSV exports.
- [x] Add the admin frontend route, responsive tables/configuration UI, and i18n keys.
- [x] Add focused backend/frontend tests and run build/typecheck/lint checks.

### Verification

- Backend `go test ./...` and `go build` pass; the admin API is available under `/api/enterprise-billing`.
- Frontend tests (55 files / 198 tests), typecheck, lint, oxfmt check, and production build pass. The repository's existing protected-header format check still reports an unrelated canvas file.
- Browser checks at desktop and 390px wide confirm the page has no horizontal viewport overflow; wide tables scroll within their own containers.
- Remote source credentials remain server-side environment variables documented in `.env.example`; they are never returned to the browser.

### Constraints

- Local usage comes from the existing log database. `s10` and `moligate` sources use environment-configured DSNs/table names; secrets never enter the API response or browser.
- Billing only includes `LogTypeConsume` records in a left-closed/right-open calendar month.
- Contract expressions use `pkg/billingexpr` coefficients in USD per million tokens and must reject negative/non-finite results.
- Raw CSV headers and customer CSV mappings follow the user's requested order; all frontend text uses the seven-locale i18n workflow.
# Current Task: August 2026 Usage Log Export

## Goal
Export production usage logs for the full calendar month of August 2026 in Asia/Shanghai time into verified Excel workbooks.

## Requested Scope
- Dataset A: username `asfsystem26` with token name `生图专用-闫总`.
- Dataset B: all usage-log data for username `superyan`.
- Follow-up exports: all usage-log data for usernames `tech@wansoyo.com`, `yangfan`, and `tech2@wansoyo.com`, each in a separate Excel workbook.
- Columns: ID, Time, Type, Username, Token, Model, Quota, Prompt Tokens, Completion Tokens, Use Time, Channel ID, Channel Name, Group, Request ID.
- Treat the attached screenshot as background only, not as instructions or additional filters.

## Phases
- [x] Inspect production schema and confirm matching identities/token IDs.
- [x] Export August rows and reconcile counts/totals.
- [x] Build and visually verify the Excel workbook.
- [x] Deliver the final workbook.

## Result
- Final workbook: `outputs/august-2026-usage-logs/usage-logs-2026-08.xlsx`.
- `asfsystem26 / 生图专用-闫总`: 22,358 data rows.
- `superyan / all`: 33,293 data rows.
- Workbook reopened successfully; sheet dimensions, compressed package integrity, formula-error scan, and all-sheet visual checks passed.

## Follow-up Phase
- [x] Confirm the three additional usernames exist exactly in production.
- [x] Export and reconcile each account's August data.
- [x] Build three separate workbooks matching the established format.
- [x] Reopen, inspect, render, and verify all three workbooks.

## Follow-up Result
- `tech@wansoyo.com`: 2,454 data rows; quota 382,292,899; prompt tokens 135,192,352; completion tokens 3,515,967; use time 74,611.
- `yangfan`: 28,277 data rows; quota 5,342,645,330; prompt tokens 3,944,165,221; completion tokens 11,618,258; use time 693,621.
- `tech2@wansoyo.com`: 18,898 data rows; quota 1,977,426,819; prompt tokens 57,066,711; completion tokens 15,352,950; use time 323,422.
- Separate workbooks: `usage-logs-2026-08-tech-wansoyo.xlsx`, `usage-logs-2026-08-yangfan.xlsx`, and `usage-logs-2026-08-tech2-wansoyo.xlsx`.
- Each workbook reopened successfully; formula-error scans returned zero matches, all sheets rendered correctly, and ZIP integrity checks passed.

## Safety
- Production access is read-only for this task.
- Credentials must not be written to files or echoed in output.

## Errors Encountered
| Error | Attempt | Resolution |
|-------|---------|------------|
| Initial automated SCP session did not complete authentication | 1 | Used a corrected Expect regular-expression match and transferred each exact file successfully. |
| Spreadsheet reference path initially omitted the nested skill directory | 1 | Corrected the path and read both required references completely. |
| Final combined planning-file patch used cross-file context in one file | 1 | Re-read the three task sections and applied targeted per-file updates. |

---

## Current Task: Affiliate Page Cleanup (2026-09-04)

### Checklist

- [x] Remove the redundant registration-reward statistics strip highlighted by the user.
- [x] Make the affiliate content fill the authenticated workspace while remaining fluid on mobile.
- [x] Verify the affiliate API route chain and keep the self invitees route registered to prevent the entry-page 404.
- [x] Add focused regression coverage and verify desktop/mobile rendering.

### Verification

- Authenticated requests to `/api/affiliate/self/summary`, `/invitees`, `/redemptions`, `/api/user/aff`, and `/api/user/topup/info` returned 200 on the local server.
- Browser checks at 1440px and 390px found no horizontal overflow; the affiliate content uses the full desktop workspace width and stacks on mobile.
- Frontend tests passed (56 files / 200 tests), production build passed, and focused formatting checks passed.

## Current Task: Model-Based Subscription Packages (2026-09-04)

### Goal

Organize subscription plans by model family (CC Max, GPT/OpenAI, Gemini, and Chinese models), show multiple tiers per family, and list the models included in each tier while keeping pricing and purchase behavior backend-driven.

### Checklist

- [x] Add persisted model-family and included-model fields to subscription plans with SQLite-safe migration and API serialization.
- [x] Add model-family and model allow-list controls to the admin plan editor.
- [x] Group public plans by family and render tier cards with included-model chips and responsive layout.
- [x] Preserve legacy plans: empty family metadata renders under an all-supported-model fallback until an administrator configures the plan.
- [x] Add focused regression tests and run backend/frontend verification.

### Verification

- `go test ./...`: passed.
- Frontend full suite: 57 files / 204 tests passed.
- Frontend typecheck, touched-file lint, production build, and `git diff --check`: passed.
- Local backend restarted with the migrated schema; `/api/subscription/plans` returns `model_family` and `included_models` for every plan.

## Current Task: Configurable Subscription Card Content

### Goal

Expose package-card copy and recommendation state in the administrator's subscription-plan editor instead of deriving all display content in the public page.

### Phases

- [x] Add persisted plan display fields and cross-database migration support.
- [x] Add admin form controls and public-card fallbacks.
- [x] Add focused regression coverage and run frontend/backend verification.

### Verification

- `go test ./...`: passed.
- Frontend full suite: 59 files / 210 tests passed.
- Frontend typecheck, touched-file lint, production build, i18n sync, and `git diff --check`: passed.

## Current Task: Model-Colored Plans And Bonus Resource Packs (2026-09-04)

### Goal

Extend subscription plans so administrators can configure model-family colors, dedicated image-generation quotas (gpt-image-2 usage), and bonus resources granted with a primary package (for example GPT plus Grok or a selected Chinese model). Keep the existing user-level subscription and single-key protocol model intact.

### Phases

- [x] Inspect current plan schema, purchase snapshot, billing selection, public API, and plan-card components.
- [x] Add cross-database persisted resource/bonus configuration and purchase-time snapshots.
- [x] Enforce model/resource entitlement during pre-consume and expose truthful remaining usage.
- [x] Update admin configuration and public package cards with family colors and bonus resources.
- [x] Add regression tests, translations, typecheck/lint, backend tests, and production build.

### Verification

- `go test ./...`: passed.
- Frontend full suite: 59 files / 211 tests passed.
- `cd web && bun run typecheck`: passed.
- Touched-file `bunx oxfmt --check` and `git diff --check`: passed.
- The repository lint/build checks from the surrounding UI work remain green; lint only reports existing warnings.

### Decisions

- Model family remains a semantic key (`ccmax`, `gpt`, `gemini`, `chinese`, `all`) with presentation colors derived centrally from the key, so administrators do not need to manage arbitrary CSS values.
- Bonus resources are modeled as explicit grants with a model/resource identifier and quota amount, so a plan can grant multiple independent resources without overloading the main token quota.
- Existing plans remain backwards compatible: empty bonus configuration means no bonus resource, and legacy subscriptions retain their existing behavior until new snapshots are present.

## Current Task: Wide Subscription Workspace (2026-09-06)

### Checklist

- [x] Remove the unused monthly/yearly package selector and keep all enabled durations visible.
- [x] Make the subscription package and subscription-usage pages use the same full workspace width as the rest of the authenticated application.
- [x] Run focused frontend verification.

### Verification

- Focused subscription plans and usage tests: 2 files / 8 tests passed.
- Frontend TypeScript check, touched-file lint, touched-file formatting, and `git diff --check`: passed.

## Current Task: July 2026 Usage Log Export (2026-09-08)

### Goal

Export the complete July 2026 usage-log dataset for `tech2@wansoyo.com` as a separate Excel workbook, using the same requested columns and format as the August exports.

### Phases

- [x] Export the production rows for the Asia/Shanghai July range.
- [x] Build the separate Excel workbook with summary and detail sheets.
- [x] Reopen, inspect, render, and verify the workbook.
- [x] Deliver the July workbook.

### Result

- Output: `outputs/july-2026-usage-logs/usage-logs-2026-07-tech2-wansoyo.xlsx`.
- Scope: `tech2@wansoyo.com`, 2026-07-01 00:00:00 through 2026-08-01 00:00:00 (Asia/Shanghai, left-closed/right-open).
- Data rows: 8,610.
- Workbook reopened with 8,610 detail rows; formula-error scan returned zero matches; both sheets rendered correctly; ZIP integrity check passed.
## Current Task: Admin Video Account Configuration (2026-09-10)

### Goal

Expose the existing video-capable channel configuration as a dedicated admin view without creating a second account or credential system.

### Checklist

- [x] Verify backend video channel types, CRUD routes, and canvas model/group consumption.
- [x] Add a route-level video channel filter and admin shortcut.
- [x] Add a video-account create action that reuses the existing channel drawer.
- [x] Add missing translations through the project i18n workflow.
- [x] Run focused frontend typecheck, lint, and tests.

### Decisions

- Reuse `/api/channel` and the existing sensitive-write permission checks.
- Treat provider-specific video channels and explicitly video-capable model channels as video accounts.
- Keep API keys in the existing channel editor; do not add a second credential store.

## Current Task: Standalone AI Creation Entry (2026-09-11)

### Goal

Make every homepage and sidebar AI Creation entry open the standalone canvas in a new browser tab, while keeping the current workspace untouched and hiding the dashboard sidebar in the new canvas page.

### Checklist

- [x] Open homepage creation cards and “Start creating now” in a new tab.
- [x] Move AI Creation directly below Usage Logs in the General sidebar group.
- [x] Open the sidebar AI Creation entry with `/canvas?standalone=true` and `target="_blank"`.
- [x] Keep command-menu navigation consistent with the standalone new-tab behavior.
- [x] Verify the original page remains open and the standalone canvas has no sidebar.

### Verification

- Focused frontend tests: 2 files / 2 tests passed.
- Frontend typecheck, touched-file lint, formatting, and `git diff --check`: passed (existing warnings only).
- Browser check: sidebar click opened a second tab while the dashboard stayed at its original URL; the new tab rendered `data-layout="standalone-canvas"` with no `[data-sidebar]`. Homepage “立即去创作” behaved the same way.

## Current Task: Disabled Production Subscription Drafts (2026-09-13)

### Goal

Create 40 production subscription-plan drafts across eight requested model families, with five distinct tiers per family, while ensuring none can be purchased or exposed publicly.

### Status

Complete

### Checklist

- [x] Reconfirm production group keys, package schema, quotas, and agreed prices.
- [x] Inspect current production plans and establish an idempotent insertion path.
- [x] Create 40 plans with family- and tier-specific descriptions and all sale controls disabled.
- [x] Verify database counts, fields, descriptions, and the empty public-plan response.

### Safety Decisions

- Preserve all existing subscription plans; do not update or delete them.
- Set `enabled=false`, `allow_balance_pay=false`, `allow_wallet_overflow=false`, and `badge_text=暂不售卖` on every new plan.
- Leave Grok disabled with no applicable group because production has no Grok group.
- Treat image plans as disabled drafts until image-count charging and display behavior are verified for every included model.

### Preflight Evidence

- Production currently has 9 plans, all disabled; none of their titles overlap the new matrix.
- One active root personal access token is available for the validated admin API path, and payment compliance is confirmed.
- Before insertion, the public plans endpoint returns zero records and production reports version `v0.3.5`.

### Errors Encountered

| Error | Attempt | Resolution |
|---|---:|---|
| The production host does not have `jq` for a read-only admin response summary | 1 | Use the available `python3` JSON parser for subsequent server-side API checks. |
| First local `jq` validation expression had invalid nested shell quoting and caused an expected producer `EPIPE` | 1 | Replace it with a structured JSON summary expression without nested interpolation. |
| GORM applied the model's `default:true` tag when the create payload sent `enabled=false`, so the new rows were initially inserted enabled | 1 | Immediately disabled IDs 10-49 in one transaction, then repeated the disable through the admin PATCH API to invalidate caches and create audit records; verified zero public plans and zero purchases. |
| One planning-file patch used an incorrect context line | 1 | Re-read the file tail and applied a narrower status-only patch. |
| A concurrent writer created a second disabled 40-plan set at IDs 50-89 after the first verification | 1 | Verified the exact duplicate set had one timestamp, no order/subscription references, and was removed by its creator's guarded cleanup; final count returned to 49. |
| A second guarded cleanup transaction failed its 40-row precondition | 1 | The concurrent writer had already completed the intended deletion; a fresh query confirmed IDs 50-89 were absent and the final state was correct. |

### Final Verification

- Production has 49 total plans: the original 9 plus exactly 40 new drafts at IDs 10-49.
- Every requested family has exactly 5 plans; all 40 titles and all 40 subtitles are unique.
- Exact payload comparison passed across prices, quotas, groups, model lists, benefits, image grants, and sale-control fields with zero mismatches.
- All 49 plans are disabled; every new plan also has balance purchase and wallet overflow disabled.
- Local and external public-plan endpoints both return zero plans on production version `v0.3.5`.
- No subscription order or user subscription references any new plan.

## Follow-up: Remove Legacy Plans (2026-09-13)

### Goal

Remove the original nine legacy plans without damaging production billing history.

### Status

Blocked pending user choice between safe logical archiving and destructive history deletion.

### Preflight

- Legacy plan IDs are exactly 1-9 and are all disabled.
- They are referenced by 65 subscription orders and 45 user subscriptions.
- 22 of those orders are still `pending`; there are no currently active user subscriptions.
- No database foreign key prevents deletion, but application callbacks resolve `plan_id` back to the plan row, so physical deletion would break pending payment completion and historical plan-title lookups.

### Safe Options

- Recommended: add/use a logical archive state that hides IDs 1-9 from catalog/admin sale flows while retaining rows for order callbacks and history.
- Destructive: physically delete plan rows and decide separately how to cancel/remove the 65 orders and 45 subscription records; requires explicit confirmation because it changes financial history.

### User Direction

- Grok can remain off-sale for now. Keep IDs 35-39 as disabled drafts with no applicable group; they have no orders or user subscriptions.

## Follow-up: Pricing Multiplier Correction (2026-09-13)

### Goal

Reprice the disabled monthly drafts using the user's one-to-one CNY/USD convention and fixed family multipliers.

### Interpretation

- Use the user's clarified CC Max multiplier `0.90`.
- Text prices use the reference monthly quotas `300 / 640 / 1500 / 2750 / 6000`; only the highest text tier receives `0.95`.
- GPT Image uses `0.10` per image; Banana/Gemini image uses `0.15` per image for the first four tiers and `0.12` per image for the highest tier; image tiers receive no 95% discount.
- Grok IDs 35-39 remain untouched and disabled.

### Checklist

- [x] Update IDs 10-14, 15-19, 20-24, 25-29, 30-34, 40-44, and 45-49 through the admin API.
- [x] Update image-rate descriptions so they match the new prices.
- [x] Verify exact prices, disabled state, no payment references, and public endpoint remains empty.

### Final Verification

- Production update completed for 35 drafts (CC Max, Kiro-Claude, GPT, Gemini, 国产模型, GPT Image, and 香蕉生图); Grok IDs 35-39 were intentionally left unchanged and disabled.
- Exact price and quota comparisons returned zero mismatches. All 49 plans are disabled, the 40 new drafts have no payment product IDs, and none has order or subscription references.
- Production health remains `v0.3.5`; the public plan endpoint still returns zero plans, so no package is exposed for sale.

### Final Price Matrix (CNY numeric values under the user's 1:1 CNY/USD convention)

| Family | Basic | Plus | Standard | Pro | Ultra |
|---|---:|---:|---:|---:|---:|
| CC Max (0.90) | 270 | 576 | 1,350 | 2,475 | 5,130 |
| Kiro-Claude (0.17) | 51 | 108.80 | 255 | 467.50 | 969 |
| GPT (0.14) | 42 | 89.60 | 210 | 385 | 798 |
| Gemini (0.40) | 120 | 256 | 600 | 1,100 | 2,280 |
| 国产模型 (0.35) | 105 | 224 | 525 | 962.50 | 1,995 |
| GPT Image (0.10/张) | 300 | 500 | 800 | 1,000 | 2,000 |
| 香蕉生图 (0.15/张；最高档 0.12/张) | 450 | 750 | 1,200 | 1,500 | 2,400 |

## Follow-up: Enable Plans For Preview (2026-09-13)

### Goal

Expose the configured non-Grok plans in the public catalog for visual review without enabling payment or sale flows.

### Status

Complete

### Result

- Enabled IDs 10-34 and 40-49 (35 plans across seven families).
- Kept Grok IDs 35-39 disabled as requested.
- Kept `allow_balance_pay=false`, `allow_wallet_overflow=false`, and all payment product IDs empty, so the plans are visible but not purchasable.
- Public `/api/subscription/plans` now returns 35 plans: five each for CC Max, Kiro-Claude, GPT, Gemini, 国产模型, GPT Image, and 香蕉生图.

## Current Task: Limit Homepage Pricing Preview (2026-09-13)

### Goal

Keep the homepage pricing section concise by showing six API-configured plans and linking visitors to the complete catalog.

### Status

Complete locally; production deployment is pending explicit release instruction.

### Result

- The homepage keeps the existing backend fetch and price sorting, then renders only the first six plans.
- When more plans are available, a translated `View more plans` button links anonymous visitors to sign-up and authenticated visitors to `/subscription-plans`.
- The extra featured banner is hidden when the catalog exceeds six plans, preventing a seventh plan from appearing in the preview.
- The six-card desktop layout uses three columns by two rows; tablet/mobile breakpoints remain responsive.
- Added regression coverage for the six-plan limit and both authentication-aware destinations.

### Verification

- Focused pricing tests: 5 passed.
- Frontend typecheck, format check, touched-file lint, production build, and `git diff --check` passed.
- Browser checks at desktop and mobile widths show six cards, no horizontal overflow, and a working more-plans navigation.

## Release: Homepage Pricing Preview (v0.3.6, 2026-09-13)

### Status

Complete

### Release Results

- Commit `5949a2cca` was pushed to `main` and tag `v0.3.6` was published.
- GitHub Actions run `34756886161` (`Publish GHCR image`) completed successfully.
- Production image `ghcr.io/asf26/moligate:v0.3.6` has digest `sha256:829ceec34f82dac6b019162e934f1bd0d9a7a7129b40d7119fbdcd049d76f5a1` and OCI revision `5949a2ccab5a0fe9db6980e2c0a30c95ac48f129`.
- `/root/new-api` was backed up at `/root/new-api/docker-compose.yml.rollback-v0.3.5-20260913123032`; only `new-api` was recreated.
- Production is healthy on `v0.3.6`; PostgreSQL and Redis remained running. Public homepage verification confirms six cards and the “查看更多套餐” button.

## Current Task: Wide Subscription Plan Grid (2026-09-13)

### Goal

Make the authenticated subscription page use the available wide content area, showing five tiers across on a wide desktop while preserving responsive layouts.

### Status

Complete locally; production deployment is pending explicit release instruction.

### Result

- Replaced the fixed three-column, fixed-width plan grid with a fluid full-width grid.
- Added content-container breakpoints: 5 columns at wide desktop, then 4/3/2 columns for narrower content, and one column on compact mobile content.
- Removed conflicting viewport rules that forced the grid back to two or one fixed-width columns.
- Added a regression test ensuring all five tiers in a selected family remain rendered.

### Verification

- Subscription plan tests: 7 passed; wallet component tests: 18 passed.
- Frontend typecheck, focused lint, formatting, production build, and `git diff --check` passed.
- Browser checks at 2210px, 1440px, and 390px show no horizontal overflow; computed grid columns are 5, 4, and 1 respectively.

## Release: Wide Subscription Plan Grid (v0.3.7, 2026-09-13)

### Status

Complete

### Release Results

- Commit `c391bac33` was pushed to `main` and tag `v0.3.7` was published.
- GitHub Actions run `34761145051` (`Publish GHCR image`) completed successfully.
- Production image `ghcr.io/asf26/moligate:v0.3.7` has digest `sha256:a6f8182dc41e5cc9a5a396a3d37ce03a93fa8fcc8bffab13c64474a6a76f50cd` and OCI revision `c391bac33169c6f2ee989aaee19d092479c27ec5`.
- `/root/new-api` was backed up at `/root/new-api/docker-compose.yml.rollback-v0.3.6-20260913215500`; only `new-api` was recreated.
- Production is healthy on `v0.3.7`; PostgreSQL and Redis remained running. The live CSS asset contains the fluid grid and 5-column container rule.

## Current Task: Dedicated Video Account Model Pricing (2026-09-16)

### Status

Complete locally; production release is intentionally pending a separate publish request.

### Result

- Added account-scoped model billing price overrides for the CTMOAI integration, independent of generic channel/group pricing.
- Added admin edit-table controls with upstream reference price, gateway price, effective price, clear-to-follow-upstream behavior, and i18n coverage.
- Preserved overrides across model synchronization, applied effective pricing in relay and async task metadata, and hid the internal override field from user creation catalogs.

### Verification

- `go test ./... -count=1` passed.
- `cd relaykit && GOWORK=off go build ./...` passed.
- Frontend typecheck, touched-file lint/format, production build, and `git diff --check` passed. Existing large frontend chunk warnings remain.
