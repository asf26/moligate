# Findings & Decisions

## Requirements
- Pull the latest canonical new-api upstream changes.
- Merge them into the user's project while preserving project-specific work.
- Verify the merged application has no identified issues.
- Publish the verified result to `64.83.15.114` using the established process.
- Verify the deployed service after release.

## Research Findings
- Current branch is `main` at `fbacf673` (`v0.2.31`) and matches `origin/main`.
- Canonical upstream remote is `https://github.com/QuantumNous/new-api.git`; fetched `upstream/main` is `e2c7aa7b1` (2026-08-15).
- The latest existing merge from upstream is `e9ba8408` (2026-07-17), followed by project-specific subscription changes.
- There are no modified tracked files. Existing untracked paths are `.playwright-cli/` and `output/`; the three planning files were added by this task.
- The repository contains `docs/assistant-release.md` plus Docker Compose files, which are the likely source of the established release process.
- `docs/assistant-release.md` documents Tauri desktop-assistant artifacts and is not the web service deployment workflow.
- `docker-compose.yml` defines the application, PostgreSQL, and Redis stack; `docker-compose.override.yml` overrides the application image to `ghcr.io/asf26/moligate:latest`.
- The likely server workflow is therefore: publish the `latest` GHCR image, then refresh the Compose application container while preserving database volumes and production configuration. This remains to be confirmed against CI and the live server.
- Repository releases use project tags such as `v0.2.29`, `v0.2.30`, and `v0.2.31`; `v0.2.31` points at the current `main` revision.
- GitHub Actions contains `ghcr-image.yml`, `release.yml`, and other image-build workflows. Their trigger and tag semantics must be inspected before publishing.
- Existing history repeatedly merges `upstream/main` into the project branch, matching the requested synchronization model.
- `.github/workflows/ghcr-image.yml` runs on `v*` tag pushes and builds `ghcr.io/asf26/moligate:<tag>` plus a SHA tag for `linux/amd64`.
- The GHCR workflow does not explicitly publish `latest`; this conflicts with the checked-in Compose override and must be reconciled with the live server state before release.
- `.github/workflows/release.yml` is manual-only and builds standalone binaries; it is not automatically part of the tag-triggered server image release.
- Fetched `upstream/main` from `a63364d1` to `e2c7aa7b1` (2026-08-15 14:18 +0800).
- Divergence is 75 project-only commits and 108 upstream-only commits.
- Upstream changes span roughly 2,112 paths and include a major frontend layout migration from `web/default` into `web`; project-only changes span 268 paths and include substantial subscription, affiliate, monitoring, and UI customization.
- A conflict inventory and deliberate resolution are required before the real merge because both sides changed overlapping backend and frontend domains.
- `git merge-tree` preflight reports backend content conflicts in user, subscription, top-up/payment, model/misc controller, routing, validation, and Codex constants code.
- Frontend conflicts combine ordinary content conflicts with the upstream `web/default` to `web` migration and upstream removal of `web/classic`; project-added default-theme features need to land in their new `web/src` locations.
- A local recovery branch `codex/pre-upstream-sync-20260815` points to the pre-merge revision `fbacf673`.
- The verified merge commit is `8f5d18ce21579c03db3d2690e8cbe1ce8ad74406`, with upstream parent `e2c7aa7b1`.
- Release tag `v0.2.32` was pushed to `origin`; the tag-triggered GHCR workflow completed successfully and published an image whose OCI revision is the merge commit.
- The production Compose project is `/root/new-api` on `64.83.15.114`; its application now runs `ghcr.io/asf26/moligate:v0.2.32` with image digest `sha256:0e56307aaad70d2f3cbd174d33823df08faacae9a55d66c2f27e8185a1505dbe`.
- Production verification passed through both `https://moligate.com/api/status` and port `3000`; PostgreSQL and Redis remained running and the application health check is healthy.
- The real merge produced exactly the preflighted conflict classes; no unexpected tracked worktree changes appeared.
- Generated frontend artifacts in conflict include `web/bun.lock`, translation reports, and `routeTree.gen.ts`; these should be regenerated from resolved source/configuration rather than manually merged where project tooling supports it.
- Backend resolution decisions: keep upstream's newer request/session/cache/rate-limit behavior; preserve project-specific affiliate, assistant-version, monitor, subscription-payment result routes, recharge bonus/invite ranking, and quota-safety behavior; merge both where the same endpoint changed.
- `controller/model.go` can take the upstream implementation because it supersedes the older project model-list branching with request auto-groups, matching-name limits, and empty-list safety.
- `controller/misc.go` should keep project status fields while adopting upstream's fixed default theme and OIDC effective display name.
- `router/api-router.go` already contains most upstream security changes after auto-merge; retain project affiliate/subscription routes and log export, but remove the obsolete classic-only `DeleteHistoryLogs` route because upstream removed its controller.
- `makefile` should follow the official `web/` topology and include the upstream `test` target; the old classic build target is no longer valid after the official frontend migration.

## Technical Decisions
| Decision | Rationale |
|----------|-----------|
| Keep server credentials out of repository files and command output | Credentials are operational secrets and should only be supplied directly to the connection mechanism. |
| Confirm the live image reference before choosing a release tag | The repository's tag workflow publishes versioned tags, while the checked-in Compose override references `latest`. |
| Preflight the merge before changing the worktree | The divergence contains major overlapping changes and a frontend directory migration. |
| Keep upstream's new frontend topology and port project customizations into it | This incorporates the original repository's full structural update without discarding project-specific functionality. |

## Issues Encountered
| Issue | Resolution |
|-------|------------|
| Merge stopped with content, modify/delete, and rename-location conflicts | Resolve backend business behavior explicitly; accept official removal of classic frontend; port default-theme custom files into `web/src`; regenerate generated artifacts. |

## Resources
- Repository root: `/Volumes/gavinssd/WorkSpace/AiSpace/moligate`
- Release instructions: `/Volumes/gavinssd/WorkSpace/AiSpace/moligate/docs/assistant-release.md`
- Production image override: `/Volumes/gavinssd/WorkSpace/AiSpace/moligate/docker-compose.override.yml`

## Visual/Browser Findings
- None.

## Subscription Card Configuration Discovery

- The admin entry point is `/subscriptions` (sidebar label `Subscription Management`); create/edit opens `subscriptions-mutate-drawer.tsx`.
- Existing plan fields already configure title, subtitle, CNY price, total/daily/weekly/monthly quota, duration/reset periods, API-key groups, purchase limit, enable/payment flags, model family, and included model names.
- The public card still derives its recommendation badge and most benefit copy in `subscription-plans-card.tsx`; there are no persisted fields for recommendation, badge label, promotion copy, or custom benefit rows.
- `SubscriptionPlan` is auto-migrated for MySQL/PostgreSQL and has a manual additive SQLite table path in `model/main.go`; any new display fields must be added to both paths.

---

## Current Investigation: Order History Visibility

### User Requirements
- Explain the current order-history logic.
- Explain why some orders may not be displayed.
- Investigate the deployed instance identified by the user; do not expose or persist the supplied credentials.

### Visual Findings
- Image 1: application modal titled “计费历史” shows four successful WeChat-pay records, page size 50, page 1/1, with dates 2026-08-12, 2026-07-31, 2026-07-27, and 2026-07-23.
- Image 2: WeChat search for “力门” shows at least five -30.00 transactions, including 2026-07-17, and states the app only supports searching account statements from 2025-08-01 onward. The fifth transaction is not visible in Image 1, suggesting either application-side filtering/pagination or a different order set.

### Code Findings
- The modal calls `GET /api/user/topup/self?p=<page>&page_size=<size>` for ordinary users and `GET /api/user/topup` for admins.
- Ordinary-user list and order-number search both apply `user_id = current user` and `create_time >= now - 30 days`, then sort by `id DESC` and paginate. They do not filter by status, so success/pending/expired rows in the window can all appear.
- Admin list/search is global and has no 30-day cutoff.
- Frontend default page size is 10, selectable through 100; backend also caps page size at 100. The screenshot uses 50, so its `total=4` is not a pagination artifact.
- The rolling 30-day cutoff was introduced in commit `b2e62a44e` as query/DoS hardening. The deployed `v0.2.33` revision is the same local HEAD, `ba73606a32aa11bccd5ee87df6be6c85d0417350`, and contains this logic.

### Production Findings
- Production server time during inspection was 2026-08-17 03:41 UTC (11:41 Asia/Shanghai), making the current cutoff approximately 2026-07-18 11:41 Asia/Shanghai.
- User 94 has 11 rows in `top_ups`; 4 satisfy the rolling 30-day predicate, exactly matching the modal's total.
- The four visible rows are successful orders created on 2026-08-12, 2026-07-31, 2026-07-27, and 2026-07-23.
- The missing WeChat transaction is present in `top_ups` as order `USR94NO3OmiCq1784276984`, created 2026-07-17 16:29:44 Asia/Shanghai, completed 16:31:28, `wxpay`/`epay`, `success`, amount 100, money 30.
- That row is older than the rolling cutoff by about 19 hours at inspection time. It is hidden, not deleted or failed.
- Older successful rows from June and May also remain in the database and are omitted from the ordinary-user view for the same reason.

---

## Light Homepage Redesign Findings

- `origin/main` was fetched and local `main` fast-forwarded from `0993acdc9` to `e9cfcb904` without touching existing untracked planning or browser artifacts.
- The reference homepage uses a compact header, a two-column hero, a code/API demo, model-family groupings, a benefit grid, an onboarding sequence, pricing/FAQ content, and a final registration CTA.
- The current app already has reusable `PublicLayout`, `PublicHeader`, `Footer`, `AnimateInView`, and `HeroTerminalDemo` components. The default homepage is rendered only when the configured custom content endpoint returns empty; iframe/HTML/Markdown custom content must remain unchanged.
- Existing locale keys cover the current hero, feature, stats, CTA, and navigation copy, so the redesign can avoid direct locale JSON edits and preserve all seven supported locales.
- The redesign will use a light page-specific visual system and keep the existing system name/logo and authenticated dashboard routing dynamic.

## Reference-Fidelity Homepage Findings

- The live reference is a centered, single-column marketing page rather than a dashboard-style split hero. The public header is only brand, `文档`, and `进入控制台`.
- The exact content order is: hero and proof strip (top 65, height 561.75), model-family rail (top 626.75, height 374), six benefit cards (top 1000.75, height 587), one code integration panel (top 1587.75, height 401), pricing (top 1988.75, height 799), FAQ (top 2787.75, height 600), and final CTA (top 3387.75, height 370).
- Reference copy includes `一站式 AI 模型中转网关 Claude · GPT 国内直连`, `18+ 模型`, `多 SDK 兼容`, `中国支付`, and `tf-request-id 全链路追踪`.
- The model rail has Claude, GPT, and Codex rows with pill-shaped model names. The benefits are six equal cards: Claude Code compatibility, one key/multiple providers, subscription + usage, China-friendly access, transparent billing, and complete support.
- The integration section uses tabs for Claude Code, Anthropic SDK, OpenAI SDK, and curl; the initial example is an environment-variable shell snippet.
- Pricing shows an Ultra announcement bar followed by Basic, Plus, Standard, Pro, and Ultra cards. FAQ is a six-row accordion with a plus affordance. The final CTA is a centered bordered panel.
- The implementation should preserve configured custom home content, auth-aware links, dynamic system name/logo, and protected project attribution while using page-scoped CSS for the reference-like header and light theme.

## Local Demo Environment Findings

- Backend process `go run main.go` is active on `localhost:3000`; frontend process `bun run dev --host 0.0.0.0 --port 5173` is active on `localhost:5173`.
- Frontend proxy requests to `/api/status`, `/api/home_page_content`, and `/api/subscription/plans` all complete with HTTP 200.
- The browser's only captured HTTP error during the unauthenticated state is `POST /api/user/auth/refresh` with 401, which is the expected response when no refresh cookie exists.
- Local SQLite currently has six enabled subscription plans (Starter, Professional, Team, Studio, Business, Ultra), with compliance confirmation enabled, so the pricing component can remain backend-configured.
- Demo account `homepage_demo` was registered through `POST /api/user/register` and logged in through `POST /api/user/login`; an API key named `Homepage demo key` was created through the authenticated token endpoint.
- Sample records are local-only: four usage-log rows, four dashboard quota-data buckets, three successful demo top-ups, and one active Team subscription snapshot. Existing users and plans were left intact.

## Local Demo Environment Final Verification

- The local Go backend is running as `/tmp/moligate-local-server` in detached `screen` session `moligate-local`, listening on `localhost:3000`; the frontend dev server remains on `localhost:5173`.
- The local backend was restarted with `CRITICAL_RATE_LIMIT_ENABLE=false`, `GLOBAL_API_RATE_LIMIT_ENABLE=false`, and `GLOBAL_WEB_RATE_LIMIT_ENABLE=false` only for development inspection. No production service or configuration was changed.
- Login for `homepage_demo` returns HTTP 200 after the restart. The earlier 429 was caused by the default critical limiter being exhausted during automated route inspection.
- Authenticated browser navigation verified `/dashboard/overview`, `/dashboard/models`, `/keys`, `/usage-logs/common`, `/usage-logs/task`, `/wallet`, `/subscription-plans`, `/affiliate`, and `/profile`; each rendered without a page-level alert or visible request-error copy.
- The local database still contains the four seeded quota-data buckets, four demo usage logs plus normal login audit rows, three successful demo top-ups, and the active Team subscription after backend restart.
- The final frontend checks passed: typecheck, format check, targeted lint, focused homepage tests (5 files / 9 tests), production build, and `git diff --check`.

## Pricing Final Design

- The public pricing section still reads from `GET /api/subscription/plans`, filters disabled records, and sorts enabled plans by configured price rather than hardcoding the reference site's amounts.
- The reference structure is preserved: pricing kicker and heading, recommended-plan intro, highest-tier announcement, plan cards, quota-limit bullets, subscription CTA, and overflow billing note.
- Six configured local plans render as Starter, Professional, Team, Studio, Business, and Ultra. Team is marked recommended and Ultra is highlighted as the newest/highest tier.
- Desktop and 390px mobile browser checks show readable cards and no horizontal overflow. In an unauthenticated context the public header shows `登录`; after login it shows `控制台`.

## Billing Layout Discovery (2026-08-29)

- The supplied reference URL `https://token-gateway.com/dashboard/billing` requires authentication and redirects an unauthenticated browser to `https://token-gateway.com/login`; its authenticated DOM cannot be inspected without reference-site credentials.
- The local equivalent route is `/subscription-plans`, rendered by `SubscriptionPlansPage` in `web/src/features/wallet/subscription-plans-page.tsx`; it already consumes the same public/backend plan and subscription APIs used by the homepage.
- The overview setup block is specifically implemented inside `web/src/features/dashboard/components/overview/overview-dashboard.tsx` (`SetupGuideBackdrop`, `setupGuideExpanded`, and the setup guide render branches), so removing it can be scoped to the overview without removing the standalone `/setup` route or unrelated OAuth/2FA setup instructions.

## Overview And Billing Implementation (2026-08-29)

- `OverviewDashboard` now renders `SummaryCards` first; the setup-guide cards, request preview, quick actions, setup persistence, and setup-only API queries were removed.
- The authenticated subscription route remains `/subscription-plans` and still uses the backend subscription/public-plan APIs and existing purchase dialog.
- The billing surface now adds a balance chip, a framed active-subscription summary, responsive plan cards, and page-scoped coral/teal emphasis without hardcoding plan data.
- Enabled plans are sorted by configured price for display. A configured `Standard` plan is preferred for the recommendation; otherwise the middle visible tier is recommended, while the highest tier receives the highlighted treatment.
- Browser verification at 1332px and 390px found no horizontal overflow; overview text no longer includes setup-guide copy; opening a plan still opens the purchase dialog.

## Authenticated Workspace Visual Audit (2026-08-31)

- The local Go API is healthy on port 3000. A fresh Rsbuild process is available on port 3001 because the project dev command first attempts the occupied API port; the frontend proxy still reaches port 3000 correctly.
- The dominant cross-page issue is the default inset shell: a rounded, shadowed `SidebarInset` wraps the entire viewport, creating a large nested white panel around every dashboard page. This is especially noticeable on keys and logs, where the table then becomes another bordered rectangle inside it.
- `SectionPageLayout` uses compact but weak hierarchy: a 16–18px title, minimal header separation, and content that begins almost immediately. Improving this shared component will benefit most authenticated list/settings pages without changing feature logic.
- Overview cards are readable, but empty configurable panels reserve 18–20rem of vertical space and leave most of the viewport blank. Empty variants should be compact; populated panels can retain scrollable fixed-height bodies.
- Analytics, keys, usage logs, wallet, subscription plans, affiliate, and most settings pages already share `SectionPageLayout`; profile uses `Main` directly and needs a matching page-content class rather than a behavioral rewrite.
- Public pricing has a large decorative radial background and oversized hero. It works independently, but the authenticated workspace should remain quieter and denser for operational use.

---

## Current Release: Six-Month Order History Window

### Release Findings
- The change is committed as `0993acdc9c9a626e622d6927dd8da5a370fd0627` and tagged `v0.2.34`.
- The GHCR image published successfully and has digest `sha256:308332eb1d9172771a5844da2db580f832a1e79e40c78f82390bd8d5cc3f0df2`.
- Production `/root/new-api/docker-compose.yml` changed only the application image from `v0.2.33` to `v0.2.34`; a rollback copy was created at `/root/new-api/docker-compose.yml.rollback-v0.2.33`.
- Only the `new-api` container was recreated. PostgreSQL and Redis remained running.
- The deployed container is healthy, reports revision `0993acdc9c9a626e622d6927dd8da5a370fd0627`, and both local and public `/api/status` checks return `success=true` and `version=v0.2.34`.

---

## Infinite Canvas Integration Findings

- The requested upstream is `basketikun/infinite-canvas`, MIT-licensed, and its complete source has been placed in `web/infinite-canvas` with its licence preserved.
- The upstream app uses React Router, Vite, Zustand/localForage project persistence, and native DOM/SVG canvas interactions. It has its own project library and project editor routes, so the correct integration boundary is a separately built static application under `/canvas-app/`, embedded by the authenticated `/canvas` routes.
- New API's authenticated browser state uses a bearer access token in the main frontend and a refresh cookie. The canvas subapplication cannot import the main React store, so its bootstrap must either receive the short-lived token from an authenticated handoff route or refresh through the existing same-origin session endpoint.
- A user-scoped `infinite-canvas` token can be constrained to `gpt-image-2` and `taskminimaxh3.ModelList`; all generation requests then continue through the existing quota and relay paths.

## Canvas Navigation Regression Findings (2026-09-01)

- The full-page redirect in `web/src/routes/_authenticated/canvas/index.tsx` unmounted the parent authenticated shell, which is why the sidebar disappeared.
- `web/infinite-canvas/src/router.tsx` only registered canvas-library and project-id routes while image and video page components remained in the source tree.
- Waiting to mount the child app until the main bearer token is written to session storage removes the configuration-request race.

## Unified AI Creation Workspace Investigation (2026-09-01)

- User-reported failures cover the existing canvas, image-generation, and video-generation entries; the requested product shape is one `AI 创作` area containing all three.
- The parent routes `/canvas`, `/canvas/image`, and `/canvas/video` all render the same iframe wrapper (`-canvas-workspace.tsx`) and pass `?tool=image|video` to the child app at `/canvas-app/`.
- The child router already registers `image` and `video`; generation clients call the user-scoped gateway with `/v1/images/*` and `/v1/videos*` after loading `/api/canvas/config`.
- The parent route guard currently checks the `chat` and `canvas` sidebar modules, so a unified entry must preserve that permission gate while exposing all three child states.
- Runtime/browser inspection is still required to identify which request is failing in the reported session; do not assume the visible toast is caused by the route itself.

### Runtime evidence

- Authenticated `/canvas` and `/canvas/image` load successfully and `/api/canvas/config` returns `200` with a scoped key and model list.
- Reproducing an image generation from the UI sends `POST http://localhost:3001/v1/images/generations`, which returns `404 Not Found`; the child app is using the configured relative `/v1` base URL, but the Rsbuild dev server is not forwarding `/v1` to the Go API on port `3000`.
- The visible `This page could not be found` message is therefore a development proxy/routing failure, not an image model validation failure. The same path must be checked for video requests after the proxy is repaired.
- After adding the `/v1` proxy, the request reaches Go and returns a truthful `503 model_not_found`: the local database has no enabled channel for `gpt-image-2`. The current canvas config advertises fixed image/video models even when no matching upstream channel is available, so the UI needs a setup-aware failure state (or a configured local channel) in addition to the proxy fix.

### Consolidation design

- The parent authenticated sidebar currently renders three separate links (`Creative Canvas`, `Image Generation`, `Video`) under the chat group. They can be replaced with one `AI Creation` link while retaining `/canvas/image` and `/canvas/video` as deep links.
- `CanvasWorkspace` currently renders only the child iframe. A compact parent toolbar with three segmented tool links can provide the unified workspace context without changing the upstream child app or its router.
- The child app's configured base URL is intentionally same-origin `/v1`; adding `/v1` (and compatible task prefixes) to the Rsbuild proxy is the correct local-development fix. Production Go routing already owns these paths.

### Follow-up runtime checks

- The embedded image workbench now reaches the relay after the proxy change: `POST /v1/images/generations` returns a structured `503 model_not_found` from Go instead of the previous frontend `404` fallback.
- The error is caused by the local database having zero configured channels, not by a missing image route. A production deployment still needs an enabled image/video channel; the UI should explain that prerequisite rather than hide it behind a generic request-failed toast.
- The current parent component is rendered directly in a unit test without a TanStack Router provider, so the unified tool switcher should remain testable without router-only hooks (or the test must explicitly provide a router).
- The video workbench follows the same corrected path: `POST /v1/videos` reaches the Go relay and returns `503 model_not_found` only because the local database has no enabled video channel.
- A fresh `/canvas` navigation has no console errors or config toast; the remaining visible issue is the duplicated navigation, which can be fixed independently in the parent shell.

### Persistent Workspace Correction

- The initial unified shell still used three outer page routes and changed the iframe source, which caused the child application to reload. That does not match the requested single-workspace interaction.
- The parent canvas route now keeps one `CanvasWorkspace` mounted for `/canvas`, `/canvas/image`, and `/canvas/video`; all three URLs resolve to the same recent-canvas editor without rendering a separate child-page component.
- `CanvasWorkspace` preserves one iframe. Image and video are created through the upstream editor's native toolbar and node system, so no parent-to-child route switching is needed.
- Upstream verification: `basketikun/infinite-canvas` main is `ed013e8e5ce8ccab47cf2fc779f8e94555eb4c23` (2026-08-27); the local embedded app is based on that current upstream revision plus project integration changes.

### Unified Canvas Fidelity Correction

- The parent-level three-tab toolbar and route-message bridge were removed after comparing the requested screenshot with the current upstream application. Those controls incorrectly treated canvas, image, and video as separate page destinations.
- The single `AI 创作` entry now mounts the current upstream editor in `?mode=recent` mode. The editor's native toolbar exposes `图片`, `视频`, and `生成配置` node actions in the same canvas workspace.
- Legacy `/canvas/image` and `/canvas/video` URLs remain routable as aliases to the same mounted workspace, but they are no longer sidebar items or the normal selection model.
- Browser verification confirms the parent stays at `/canvas`, the child iframe remains a single node, and creating image/video nodes leaves both the parent URL and iframe identity unchanged.

### Embedded canvas sizing and legacy-route guard

- Removing the upstream standalone `UserLayout` exposed a height dependency: Ant Design's `.ant-app` wrapper collapsed to content height inside the iframe. The embedded stylesheet now gives `#root` and its direct `.ant-app` child an explicit `height: 100%`.
- The old `?tool=image/video` handoff and child `/image`/`/video` routes could reintroduce page-level switching. They now resolve to the same recent-canvas entry; the native toolbar remains the only image/video selection surface.

## Platform-Managed Canvas Investigation (2026-09-01)

- `GET /api/canvas/config` currently returns `base_url`, one scoped API key, and hard-coded image/video model arrays. It does not query the signed-in user's accessible groups or enabled model abilities.
- The controller updates or creates one `infinite-canvas` token with a fixed model allow-list. That design cannot label the same model by group and may advertise a model for which the user's group has no enabled channel.
- The requested video documentation page is a dynamic New API frontend. Its static HTML loads JavaScript bundles but contains no route body, so the actual stable-video protocol must be extracted from those official assets or a live browser session.
- The local child already has prompt-source scheduling and several independent startup fetch paths. The visible generic `请求失败` toast must be tied to an exact URL/status before changing error handling.
- The official `special-stable-video-api.md` contract uses `POST /v1/videos`, `GET /v1/videos/{task_id}`, and `GET /v1/videos/{task_id}/content`; it explicitly requires clients to discover the current Key's models and capabilities through `GET /v1/models`.
- Stable-video models live behind a named routing group and the same model can be exposed differently per Key. One scoped canvas token per usable group, followed by concurrent same-origin `/v1/models` requests, preserves the platform's existing permission and model-list semantics and gives the UI an exact group label for every choice.
- The existing child model picker already renders `model（channel.name）`; platform groups can therefore map directly to managed runtime channels without adding a second selection concept.
- The existing Go Sora task adapter already forwards JSON requests to `/v1/videos` and polls the matching status endpoint. The missing upstream integration is that `ChannelTypeNewAPI` is not mapped to this task adapter, and the content proxy does not construct authenticated upstream content URLs for that channel type.
- The stable-video document accepts public URL arrays for reference media and provides an upstream media-upload endpoint. The current canvas sends reference images as multipart files, so stable-model requests need an explicit conversion/upload path rather than assuming the generic Sora multipart body is accepted.
- The local runtime database currently has no enabled channels or abilities. The correct canvas behavior in this state is an empty platform-model notice, not a startup error or a list of hard-coded models that will fail at generation time.
- Runtime verification confirmed `GET /api/canvas/config` returns 200 without a `base_url` field. A scoped key is created separately for each accessible group that has image/video abilities, and each key is used against the same-origin `/v1/models` endpoint so model options retain the group identity.
- Stable-video reference images cannot be sent directly from the browser to the upstream upload host without exposing routing details. The platform now selects the NewAPI channel first and proxies `/v1/videos/media` to that channel's `/api/sd-media/upload` endpoint server-side.

## Wallet Reconstruction Verification (2026-09-02)

- The wallet page now follows the supplied reference composition without introducing nested card stacks: a large balance/usage summary occupies the first band, followed by a primary recharge panel and a narrower support rail.
- `WalletStatsCard` keeps the current balance visually dominant and groups total usage and API requests as secondary metrics. The adjacent explainer card communicates the one-balance model without adding marketing-style decoration.
- `RechargeFormCard` still uses the existing payment, redemption, quota-conversion, and confirmation-dialog logic. Selecting a payment method now only changes selection state; the final full-width action opens the existing confirmation flow, preventing accidental dialog opens while browsing methods.
- `WalletSidePanel` reads personal billing history through `userOnly: true`, so admin sessions do not leak global order data into the user-facing wallet rail. The rail includes security assurances, support/history actions, and a compact empty/loading/order state.
- Browser verification at the default desktop viewport (`1853x907`) and an explicit mobile viewport (`390x844`) found no horizontal overflow. Mobile content stacks in the intended order and the lower support/order blocks remain reachable by scrolling.
- Browser console error logs were empty during the wallet check. The only visible recharge notice reflects the current local setting that online top-up is disabled, rather than a request failure.

## Subscription Reference Audit (2026-09-02)

- The supplied reference uses a pale blue workspace canvas, a compact white top bar, a dark navy navigation rail, and a wide content area with soft white surfaces.
- The main content order is: page title/subtitle, a horizontal current-plan summary, then a plan-selection heading with a monthly/annual segmented control, followed by five equal-height plan cards.
- The current-plan summary is horizontally structured: plan identity and manage action on the left, daily/weekly/monthly quota meters in the middle, and current-month spend on the right. The local API exposes all quota counters and reset timestamps needed for this hierarchy.
- Reference cards use a small colored plan icon, title/subtitle, price plus billing period, two short value bullets, three quota-limit progress meters, and a bottom action. Recommended and highest-tier cards have coral and mint outlines respectively.
- The current implementation has the right data and purchase plumbing but renders the active subscription as a tall vertical panel, omits plan icons/value bullets/quota meters inside cards, and uses a six-column dense grid at wide widths. The reconstruction should improve composition without filtering or inventing backend plans.
- The backend plan schema exposes one duration per record (`month`, `year`, `day`, `hour`, or `custom`), not separate billing variants. A billing-cycle control must therefore be data-aware: filter to available duration units and avoid implying an annual discount when no annual plans exist.

---

## 2026-09-01 Goal Completion Audit

- The persistent objective includes three independent product surfaces: CDK purchasing visibility, affiliate reward/detail visibility, and infinite canvas generation.
- Earlier work confirms the real upstream canvas source is present, but the full objective cannot be marked complete until the CDK and affiliate requirements are proven and the final canvas paths are reverified from current state.
- The frontend uses Base UI through the project's shadcn preset, Tailwind v4, Hugeicons, React Query, and the seven-locale i18n workflow.
- The supplied reward screenshot shows the current failure mode: a narrow, left-heavy reward surface with three isolated zero-value cards and no visible reward-rate, invite count, or inviter-to-invitee contribution context. The requested interface needs a balanced summary plus a detailed invite ledger.

## Wallet Reference Audit (2026-09-02)

- The reference is a light, dense finance workspace rather than a marketing page: a compact page header, a full-width balance/usage summary, then a 2:1 content split.
- The left primary column contains one uninterrupted recharge workflow: preset amounts in a 4-column grid, custom amount, payment method, trust indicators, and one full-width payment action.
- The right rail contains three operational support blocks: security assurances, contact/help actions, and a compact recent-order table. These are secondary to the recharge flow and use restrained borders instead of prominent nested cards.
- Balance hierarchy is explicit: current USD balance is the largest figure; total recharge, total consumption, and monthly API calls are compact secondary metrics inside the same summary band.
- The wallet reference does not contain an invitation/referral link, reward ledger, or subscription plan grid. Those belong to their dedicated routes and should not compete with recharge on this page.
- The current wallet feature is already decomposed into balance, recharge, subscription, and affiliate components. The reconstruction should preserve the existing API hooks and dialogs while changing which surfaces are composed on the wallet route.
- The wallet route currently composes only `WalletStatsCard` and `RechargeFormCard`; affiliate and subscription components are already absent from this route, so the redesign can stay scoped to balance/recharge/history/support.
- `UserWalletData` provides current quota, consumed quota, and request count but no lifetime paid-top-up total or last-updated timestamp. The reference's top summary must therefore use truthful available metrics unless a separate billing-history aggregate is loaded.
- The project uses shadcn's Base UI `base-nova` preset, Tailwind v4, Hugeicons as the configured icon system, and Public Sans. The reconstruction should use installed primitives and existing project typography instead of adding a new dependency.
## 2026-09-02 — Wallet Reference Fidelity Pass

- The new reference is a light, blue-tinted wallet workspace with a compact top bar and a two-column body.
- The first row is a wide balance summary on the left and a narrow explanatory “balance can be used for all API calls” panel on the right.
- The main left card is a dense recharge workflow: preset amount tiles in a four-column grid, custom amount input, payment-method selection, trust indicators, and one wide blue pay button.
- The right rail contains three distinct utility surfaces: security assurances, contact support, and recent order history.
- The current implementation needs to be compared against this exact geometry; the requested change is visual fidelity, not a new payment flow.
- Live browser audit at `/wallet` confirmed all payment controls, top-up configuration, and personal order queries resolve. The revised shell now uses the reference's pale-blue workspace, navy rail, wide balance band, dominant recharge column, and compact support rail.

## Enterprise Billing Discovery (2026-09-03)

- Existing `model.Log` already contains every raw field requested: ID, Unix-second `CreatedAt`, type, username/token/model, quota, prompt/completion tokens, use time, channel ID/name, group, and request ID. Consume rows use `LogTypeConsume`.
- `LOG_DB` is the configured usage database and may be SQLite, MySQL, PostgreSQL, or ClickHouse. Account configuration belongs in the primary `DB`, so a dedicated AutoMigrate model will be added to both normal and fast migration lists.
- The billing expression engine returns the evaluated amount from expressions such as `p * 1.5 + c * 7.5`; existing relay billing divides that result by 1,000,000 before converting to quota. Enterprise customer prices will therefore divide evaluated expressions by 1,000,000 to produce USD.
- Remote source connectivity is not hard-coded: `s10` and `moligate` accounts resolve DSNs from `ENTERPRISE_BILLING_S10_DSN` and `ENTERPRISE_BILLING_MOLIGATE_DSN`, with optional table overrides. The UI exposes only source readiness, never credentials.
- The admin UI will use the existing authenticated route/sidebar patterns, a month selector, account/rule editor, responsive summary/table layout, and separate raw/customer CSV exports.

## Enterprise Billing Implementation Verification (2026-09-03)

- `EnterpriseBillingAccount` is migrated in the primary database and stores a normalized username list, source, enabled flag, and one validated `billingexpr` contract rule per B-end company.
- Local usage reads `LOG_DB`; `s10` and `moligate` use server-only DSNs (`ENTERPRISE_BILLING_S10_DSN` and `ENTERPRISE_BILLING_MOLIGATE_DSN`) and optional table overrides. Channel names are hydrated from the source or primary channel table, with a stable `channel-N` fallback when a remote source does not expose channel metadata.
- Reports select `LogTypeConsume` rows within `[month_start, next_month_start)`, classify model names as text/image/video/audio, calculate USD per million tokens, and return summary totals plus paginated raw and customer rows.
- Admin routes expose account CRUD, report pagination, and two CSV exports. Raw exports use the requested 14-column order; customer exports convert timestamps to `yyyy-mm-dd hh:mm:ss`, include mapped type/model fields, duration, request ID, and contract price.
- Browser verification at desktop and 390px wide found no horizontal page overflow. Raw/customer tables use explicit minimum widths inside horizontal scroll containers, and account/report controls wrap on narrow screens.

## Affiliate Page Audit (2026-09-04)

- The red-boxed area in the supplied screenshot maps to the three-cell statistics strip inside `AffiliateRewardsCard`; it duplicated the more complete reward-point summary below.
- The entry-page 404 was not a document route failure: the page shell loaded and the failing request was an affiliate API call. The current router registers `/api/affiliate/self/invitees` alongside summary and redemption endpoints, and authenticated local requests now return 200.
- The affiliate feature's `max-w-5xl` wrapper constrained large screens unnecessarily. A fluid `w-full min-w-0` wrapper fills the content area while existing card/table breakpoints preserve narrow-screen behavior.

## Model-Based Subscription Package Findings (2026-09-04)

- The subscription API previously exposed only pricing, quota, duration, and payment metadata; it had no model-family or per-tier model list, so the requested grouping could not be represented safely in the UI alone.
- `SubscriptionPlan` now stores a normalized `model_family` key and a deduplicated JSON model allow-list. Existing rows migrate additively and retain empty values.
- The admin plan drawer is the source of truth for package assignment: choose CC Max, GPT, Gemini, Chinese models, or all-supported, then optionally narrow the tier to explicit model names.
- Public plans are grouped by configured family. Empty legacy metadata falls back to one all-supported section and uses the current model catalog for display; it is not silently split across paid families.

## Configurable Subscription Card Findings (2026-09-04)

- The administrator already controls plan title, subtitle, price, duration, quotas, API-key groups, model family, included models, purchase limits, availability, and payment methods from `/subscriptions`.
- Public-card recommendation state, custom badge copy, and benefit lines previously existed only as frontend-derived content, so reference-style marketing copy could not be configured per plan.
- `SubscriptionPlan` now persists `badge_text`, `is_recommended`, and ordered `benefits`; public cards use those values and retain generated fallback copy for legacy plans.
- Estimated credited amount, bonus percentage, model count, and remaining availability remain derived from quota, price, model, and purchase-limit settings so administrators do not maintain duplicate values that can drift.

## Model-Colored Plans And Bonus Resource Findings (2026-09-04)

- Current public plan data already has `model_family` and `included_models`, but no resource-grant or bonus-resource fields. The user-subscription snapshot stores quota totals and group restrictions but not model-family metadata.
- Current subscription pre-consume selects one active user subscription by expiry and available quota. It receives `modelName` but does not use it for entitlement matching, so model-family plans are currently presentation-only.
- A bonus such as “GPT plan includes Grok quota” must be a separately tracked quota bucket keyed by a stable resource/model identifier; adding it to the main quota would make cross-model limits impossible to enforce and report.
- Model-family colors should be generated from a centralized frontend catalog so cards, tabs, and admin controls stay consistent: Claude/CC Max orange, GPT green, Chinese models blue, Gemini amber, image resources violet/blue accent.

## Model-Colored Plans And Bonus Resource Implementation (2026-09-05)

- `SubscriptionPlan.BonusResources` stores normalized, bounded resource definitions. `UserSubscription.ResourceGrants` stores purchase-time snapshots with independent usage counters, preserving existing customer entitlements when an administrator edits a plan.
- A quota grant is selected by a stable resource key/model match and is settled independently from the primary package quota. `gpt-image-2` image requests use `image_count` and consume the validated request count at pre-consume time; failed requests refund the generation grant idempotently.
- Model-family and explicit included-model snapshots are enforced during subscription selection, so one API key can draw from multiple active packages while still routing each model to the correct purchased entitlement.
- The admin `/subscriptions` drawer is the configuration surface. Add a normal quota resource for Grok/another model or use `Add image pack` for `gpt-image-2`; the public package card and `/subscription-usage` show the resulting extras and remaining generations.
# August 2026 Usage Log Export

## User-Supplied Scope
- Full month: 2026-08-01 00:00:00 through 2026-09-01 00:00:00, interpreted in the server's Asia/Shanghai timezone.
- Include `asfsystem26` rows only when the token name is exactly `生图专用-闫总`.
- Include all usage-log rows belonging to `superyan`.
- Output the 15 requested columns in the exact requested order.
- The attached screenshot is documentary context and does not add filters such as log type, model, group, or channel.

## Production Findings
- Production application timezone is configured as Asia/Shanghai; PostgreSQL itself reports UTC.
- `asfsystem26` is user ID 1 and the exact token `生图专用-闫总` is token ID 1.
- `superyan` is user ID 10.
- `asfsystem26 / 生图专用-闫总`: 22,358 rows, types 2=19,788 and 5=2,570.
- `superyan / all`: 33,293 rows, types 2=27,160, 5=6,132, and 7=1.
- Source counts and totals were reconciled before workbook creation; transferred CSV hashes matched the server-side hashes.
- Final workbook SHA-256: `d8969a33256aae47b1c24e387c24ff6563079542892c8bc029b5388340ec51e1`.

## Follow-up Account Findings
- The three supplied strings are exact production usernames, not email-field aliases.
- `tech@wansoyo.com`: user ID 7, display name `鲸彩一号`.
- `yangfan`: user ID 11, display name `yangfan`.
- `tech2@wansoyo.com`: user ID 12, display name `鲸彩一号`.
- User requested three separate Excel files, one per account.

## Follow-up Export Findings
- `tech@wansoyo.com`: 2,454 rows, types 2=2,294, 5=155, 7=5; range 2026-08-03 13:37:40 to 2026-08-31 18:27:18 Asia/Shanghai.
- `yangfan`: 28,277 rows, types 2=25,041, 5=3,235, 7=1; range 2026-08-01 00:00:52 to 2026-08-31 23:40:48 Asia/Shanghai.
- `tech2@wansoyo.com`: 18,898 rows, types 2=17,850, 5=1,035, 7=13; range 2026-08-03 18:33:53 to 2026-08-21 18:00:55 Asia/Shanghai.
- All three exports use the requested 14 columns, exact username filtering, and a left-closed/right-open August range.

## July 2026 Usage Log Export (2026-09-08)

- `tech2@wansoyo.com` is production user ID 12, matching the August export identity.
- The July Asia/Shanghai range returned 8,610 rows, with types 2=7,446, 3=1, 5=1,153, and 7=10.
- Totals: quota 1,702,309,685; prompt tokens 57,856,230; completion tokens 5,679,406; use time 185,285.
- Earliest log: 2026-07-16 11:19:54. Latest log: 2026-07-30 18:11:44. The query used a left-closed/right-open bound for the requested month.
- The workbook contains the requested 14 columns in the detail sheet and a summary sheet with the same visual style as the August files.

---
## Admin Video Account Configuration (2026-09-10)

- Backend already exposes channel CRUD at `/api/channel`, including type filtering and the existing sensitive-write permission gate.
- Video provider channel types are present in both backend and frontend: Kling (50), Jimeng (51), Vidu (52), DoubaoVideo (54), Sora (55), and Replicate (56).
- `GetCanvasConfig` does not read a separate video-account table. It reads enabled user API keys, resolves their groups, and maps models to `image`/`video` capabilities from endpoint metadata and model-name fallbacks.
- The admin UI has no dedicated video-account page or shortcut; administrators must open the generic Channels page and manually choose a provider/type filter.
- The implementation should add a dedicated video view over the existing channel API and drawer, preserving one source of truth for credentials and canvas routing.
- Implemented `capability=video` filtering for both channel list and search endpoints. The filter includes known video provider types and channels whose model lists contain video model markers.
- Added the admin `/channels?capability=video` shortcut, localized as “Video Accounts”, with a create action that reuses the existing channel editor and preselects DoubaoVideo.

## Disabled Production Subscription Drafts (2026-09-13)

- Requested scope is 8 families x 5 tiers: CC Max, Kiro-Claude, GPT, Gemini, Chinese models, Grok, GPT Image, and Banana Image.
- Current production group keys are `cc-max`, `claude (KIRO渠道 90%高缓)`, `plus/team`, `pro号池`, `gemini`, `国产模型`, `gpt-image-2`, and `Nano Banana`; Grok has no production group.
- The admin plan API forces `currency=CNY`; current public/admin price formatting therefore treats configured numeric prices as CNY.
- New plans must remain unpublished with `enabled=false`; the public `/api/subscription/plans` endpoint should remain empty afterward.
- Existing plans are disabled and must be preserved untouched.
- Production preflight: 9 total plans, 0 enabled plans, 1 active root personal access token, and payment compliance confirmed.
- The existing admin API can be called locally on the server with the root personal access token, preserving validation, audit logging, normalization, and cache invalidation.
- The production model currently declares `Enabled bool` with `gorm:"default:true"`; GORM therefore replaced an explicit false zero value during create. IDs 10-49 were immediately set false transactionally and then PATCHed false through the admin API.
- Final exact comparison: 40/40 drafts match their intended payloads, IDs 10-49, 8 families with 5 plans each, 40 unique descriptions, zero enabled plans, zero public plans, and zero attached orders/subscriptions.
- A second writer briefly inserted IDs 50-89; its exact timestamp and zero references were validated before guarded deletion. The remaining production rows are IDs 1-49 only.
- Live price audit (2026-09-13): production has 49 plans, all `CNY`, all disabled; IDs 1-9 are legacy day-duration plans and IDs 10-49 are the eight new monthly families.
- The public status still reports quota display type `USD` with quota-per-unit `500000`, so subscription price currency and quota display currency are currently different concepts.

## Legacy Plan Deletion Preflight (2026-09-13)

- IDs 1-9 are the requested legacy plans and are already disabled.
- Production references: 65 `subscription_orders`, 45 `user_subscriptions`, 22 pending orders, 0 active subscriptions, and 0 pre-consume records for those subscriptions.
- There are no PostgreSQL foreign-key rows pointing at `subscription_plans`, but application code calls `GetSubscriptionPlanById(order.PlanId)` during payment completion and derives plan titles from `plan_id`; hard deletion would break those paths.
- User confirmed Grok can be deferred. Live check confirms IDs 35-39 are disabled, balance purchase and wallet overflow are disabled, have no applicable group, and have zero orders/subscriptions.

## Pricing Multiplier Correction (2026-09-13)

- User's stated convention is 1 CNY = 1 USD for subscription pricing.
- Applied final rates: CC Max `0.90`; GPT `0.14`; Kiro `0.17`; Gemini text `0.40`; Chinese models `0.35`; GPT Image `0.10/image`; Banana/Gemini image `0.15/image` for tiers 1-4 and `0.12/image` for tier 5.
- Text tier 5 only is discounted by 5%; image tiers are excluded from the discount.
- Production IDs 10-34 and 40-49 were updated through the administrator API with the exact matrix; IDs 35-39 (Grok) were left untouched and remain disabled.
- Verification returned zero price mismatches and zero quota mismatches. All 49 plans are disabled, the 40 new drafts have no payment product IDs or order/subscription references, and the external public plan count remains zero.
- The application still stores subscription prices as `CNY` and exposes quota display metadata as `USD`; the numeric values above follow the user's requested one-to-one convention.

## Preview Enablement (2026-09-13)

- Enabled the 35 non-Grok drafts (IDs 10-34 and 40-49) through the administrator status endpoint so the public catalog can be reviewed.
- Grok IDs 35-39 remain disabled. All seven visible families now return five plans each from the public endpoint.
- Sale controls remain closed: balance purchase and wallet overflow are false, payment product IDs are empty, and every visible plan retains the `暂不售卖` badge. This is a preview-only state, not a sales launch.

## Homepage Pricing Preview Limit (2026-09-13)

- The public homepage still consumes `GET /api/subscription/plans` and sorts by configured price, but now slices the result to six cards.
- The full-catalog button uses the existing auth-aware destination: `/sign-up` for anonymous visitors and `/subscription-plans` for signed-in visitors.
- With more than six plans, the former extra featured-plan banner is suppressed so the homepage presents exactly six package cards before the button.
- The copy is available in all seven frontend locales through the sanctioned i18n sync workflow.

## Release Verification: Homepage Pricing Preview (2026-09-13)

- Commit `5949a2cca` and tag `v0.3.6` are on `origin`; GitHub Actions run `34756886161` completed successfully.
- Production is running `ghcr.io/asf26/moligate:v0.3.6` with revision `5949a2ccab5a0fe9db6980e2c0a30c95ac48f129` and digest `sha256:829ceec34f82dac6b019162e934f1bd0d9a7a7129b40d7119fbdcd049d76f5a1`.
- Local and public `/api/status` report `v0.3.6`; the live homepage renders six pricing cards in a three-by-two desktop grid and a working full-catalog CTA.

## Wide Subscription Plan Grid (2026-09-13)

- The subscription plan grid was constrained by `repeat(3, minmax(0, 18.25rem))` and centered, leaving most of the wide content area empty.
- The grid now fills the content container and uses container-query breakpoints: 5/4/3/2/1 columns as available content width decreases.
- The layout was verified against the authenticated local page at 2210px (5 columns), 1440px (4 columns), and 390px (1 column), with zero document overflow.
- No subscription data, pricing, purchase behavior, or backend routes were changed.

## Release Verification: Wide Subscription Plan Grid (2026-09-13)

- Commit `c391bac33` and tag `v0.3.7` are on `origin`; GitHub Actions run `34761145051` completed successfully.
- Production runs `ghcr.io/asf26/moligate:v0.3.7` with revision `c391bac33169c6f2ee989aaee19d092479c27ec5` and digest `sha256:a6f8182dc41e5cc9a5a396a3d37ce03a93fa8fcc8bffab13c64474a6a76f50cd`.
- Public `/api/status` reports `v0.3.7`; PostgreSQL and Redis are healthy. The served `index` CSS includes the 5/4/3/2/1 content-container grid rules.

## Dedicated Video Account Model Pricing (2026-09-16)

- CTMOAI `/v1/models` prices were previously stored in `VideoModel.Pricing` and used directly by the relay; the admin video-account dialog had no model pricing controls.
- The dedicated integration now stores `VideoModel.BillingPricing` separately inside the account's `models_json` snapshot. Empty/absent override means follow the upstream `Pricing` value.
- `billing_prices` is accepted only on account update, keyed by model ID. It validates finite non-negative amounts, rejects unknown model IDs, and supports `null` to clear an override.
- Model sync preserves overrides by case-insensitive model ID. Relay metadata and task polling use `EffectivePricing`; user-facing creation catalogs flatten the effective price into `pricing` and omit the internal override field.
- The admin edit dialog compares upstream, gateway, and effective prices in a dense table. If the API key is changed, price payload submission is skipped because the new key may expose a different model catalog; the account can be synced and repriced afterward.
