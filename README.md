<img src="https://raw.githubusercontent.com/zhigege666/Lingshu-Home/v0.6.0/web/src/assets/lingshu-home-logo.svg" alt="Lingshu-Home logo" width="80" height="80">

# Lingshu-Home

**English** | [简体中文](README.zh-CN.md)

**An independent personal dashboard with navigation at its core.**

Maintain your links, import browser bookmarks, and compose your homepage from data sources, panels, layouts, and themes. Home provides its own admin interface, accounts, database, HTTP API, and MCP endpoint. Other services connect through optional integrations.

The jade folded-house logo is shared throughout the Web interface. [Brand assets, usage and provenance](docs/BRANDING.md) cover the scalable SVG, browser icons and touch icon.

## New in 0.6.0

**Check a delivery without writing a separate note.** A configured assistant can submit a repository, a branch and a full commit ID. Home checks the remote Git branch and any requested work item link, a merged WXP pull request, or one module in an identified WXP build batch. The **Library → AI memory inbox** labels these records as delivery checks. Other clients in the same project can look up the result later.

This opt-in feature uses a separate read-only connection from Home to Gate. The assistant keeps its existing read and propose permissions. See [delivery verification](docs/INTEGRATIONS.md#delivery-verification) and the [0.6.0 changelog](CHANGELOG.md#060---2026-12-28).

## New in 0.5.0

**Find project evidence.** Clients can read current entries first, then search a topic or version under `30-项目/<folder>/` in the same source. Home separates current memory, statements that can be checked, and paths to investigate. A configured assistant can cite the original in its proposal without asking you to paste it. See [Find project evidence](docs/DOCUMENT_LIBRARY.md#find-project-evidence).

**Keep the history when an original changes.** The old entry leaves default results. When the assistant pins a new revision of the same original for the same topic, Home can retire the unchanged, automatically verified entry and record its successor in one save. The **Library → AI memory inbox** keeps exceptions such as conflicting sources or known rollbacks for review. Read and propose permissions still suffice. Refresh the existing tool definitions in Gate after upgrading. See the [0.5.0 changelog](CHANGELOG.md#050---2026-12-28).

## New in 0.4.0

**[Project memory](docs/DOCUMENT_LIBRARY.md#project-memory).** In **Library → Memory center** or **AI memory inbox**, choose a document source, then a project. The space, source and project key identify one memory document. Multiple working folders can share it through an explicit [project binding](docs/DOCUMENT_LIBRARY.md#choose-a-project). Matching names across sources stay separate. Home saves facts and explicit decisions that match simple Markdown originals in the same source exactly. It checks the wording, ignores duplicates and sends exceptions to **Pending**. Follow evidence links and check **Needs review** for changes or conflicts.

**[Connect Codex](docs/DOCUMENT_LIBRARY.md#connect-codex-through-gate).** Use a dedicated Home token with only `documents:read` and `documents:propose`. Refresh Gate after updating Home and expose only `document_sources_list`, `project_memory_list` and `project_memory_propose` to that client. Keep direct write, all-permission and trusted-service tokens away from AI clients. Home 0.4.0 has **104 MCP tools, including 67 work tools**. The three new tools cover reading, proposing and directly saving project memory.

**Work cards and dialogs**

- **① User experience.** Work IDs share the title line. Project boards omit repeated project labels. Details open in centered dialogs with fixed actions, content and property columns, maximize/restore, and separate **Save item** (`Ctrl/⌘+S`) and **Save and close** (`Ctrl/⌘+Enter`) actions. Closing preserves drafts when needed and returns focus to the item.
- **② Developer experience.** Item, recurring-item, status and automation/execution screens reuse the existing dialog layer at all desktop sizes. Focused browser regressions cover the four supported desktop sizes, keyboard behavior and uncertain/conflicting saves.
- **③ AI Agent experience.** Short IDs, links, `requestId`, revision checks and claim protections retain their existing contracts. Action selectors and regression instructions describe the same editing flow used by people.

See the [work interaction contract](docs/WORK_ITEMS.md), [executed checks](tests/README.md) and [0.4.0 changelog](CHANGELOG.md#040---2026-12-28). Before upgrading, back up the database and mounted originals together. Follow the [upgrade and rollback steps](#keep-data-and-stop-safely) for [SQLite and PostgreSQL migration 024](docs/STORAGE.md#project-memory-migration-024).

### Included from 0.3.2

- **① User experience.** Work sidebar shortcuts now select one view at a time. Switching from Blocked to Needs my attention clears the previous scope; the heading, highlighted entry, URL and results agree. Project, archived, recurring and saved views use the same current-view semantics. Explicit combinations remain available in Filters and fields and are labeled Filtered items.
- **② Developer experience.** Derive the current sidebar entry from the actual filters, with no duplicate navigation state, new polling or fallback layer. Add a browser regression that checks real requests and matching/non-matching items, plus a [48-scenario test catalog](docs/TEST_CASES.md) covering user, developer and Agent workflows. Record execution separately from planned coverage.
- **③ AI Agent experience.** Use stable UX/DX/AG case identifiers and per-version evidence to discover, run and hand off checks. The short-ID, requestId, permission and concurrency contracts remain unchanged; compare gateway definitions with the running server before using a newly upgraded contract.

See the [navigation contract](docs/WORK_PLANNING.md#侧栏导航与组合筛选), [executed checks and commands](tests/README.md) and [0.3.2 changelog](CHANGELOG.md#032---2026-11-15). The 0.3.2 patch added no database migration, dependency or HTTP/MCP schema. Upgrades from 0.2.8 or earlier still include the breaking short-ID migration introduced in 0.3.0.

### Included from 0.3.1

- **① User experience.** Board and calendar reads avoid repeated collaboration lookups and summary copies. Real status changes and concentrated automatic creation do less database work, while preserving the short-ID interface introduced in 0.3.0.
- **② Developer experience.** Four/five-column board SQL budgets fall from 18/21 to 11/12. A normal status update uses 14 SQL calls instead of 24 and retains all four real writes. Reuse explicit transaction-local mutation context, return the board revision from its existing write, and skip empty-reference work. This optimization adds no migration, dependency, cross-request cache or fallback/retry layer.
- **③ AI Agent experience.** Preserve the 0.3.0 short-ID and `requestId` contract, workflow v4, permissions, revision conflicts and original operation receipts. A terminal update releases its claim before producing one final response; replay remains read-only. Current-request status validation and unresolved-claim protection still apply.

See the [0.3.1 performance evidence](docs/PERFORMANCE.md), [integrated measurements](docs/performance-work-0.3.1.json), [test instructions](tests/README.md) and [0.3.1 changelog](CHANGELOG.md#031---2026-11-15). Measurements identify exact source snapshots, storage conditions and tail-latency limits. Unused, paused and enabled-with-no-work observations are separate; a finite zero-tick window is not zero startup, memory or active-work cost.

### Included from 0.3.0

- **① User experience.** Cards use five-character-minimum IDs such as `00001` and `0000a` for copying, search, links and details. Existing cards are renumbered while their content, relationships, history and visible order are preserved.
- **② Developer experience.** SQLite/PostgreSQL migration **023** replaces actual card primary keys with instance-wide unique base-36 IDs. Creation uses a separate `requestId` for idempotency. Old aliases and `number/key` are removed; long card IDs and `W-n` have no runtime compatibility path.
- **③ AI Agent experience.** MCP card reads and writes use short IDs, allocated by the server. Workflow guidance advances to **v4**. Recover an uncertain creation using its original `requestId` and report the short ID with the title.

Version 0.3.0 changes card IDs, links and the item-create API. Old card links and creation bodies containing `id` are rejected. Coordinate clients and Agents, retain a complete pre-upgrade backup and refresh Gate tool definitions after upgrading. Returning to 0.2.8 or earlier requires restoring that matching backup. See the [0.3.0 changelog](CHANGELOG.md#030---2026-11-15), [card contract](docs/WORK_ITEMS.md) and [migration/recovery](docs/STORAGE.md#short-card-id-migration-023).

### Included from 0.2.8

- **① User experience.** Work retains priority, labels, responsible people, target versions, parent/dependency/predecessor relations, private/shared saved views, a calendar, advisory WIP limits and statistics from real activity. Notifications and event automation default off. Optional panels and execution records load when opened; normal item drafts and collaboration protections remain intact.
- **② Developer experience.** SQLite/PostgreSQL migrations **021–022** remain in the upgrade chain for planning, event rules, executors and their history; migration 023 then updates card identifiers. Event/rule receipts and generated work commit atomically. A fixed HTTP executor protocol persists dispatch before network I/O, serializes resource keys and keeps unknown outcomes occupied; it never blindly retries a POST. Empty/disabled automation has no periodic scan. Statistics still record actual status transitions, whose write cost is measured separately.
- **③ AI Agent experience.** Version 0.2.8 added 20 planning tools and 19 automation/execution tools: **101 total, including 67 work tools**. Version 0.4.0 adds three project memory tools, bringing the total to 104. Card references and creation follow the 0.3.0 contract above. `work:execute` explicitly requires read/write scopes; executor configuration and manual resolution also require Owner. `space_current` reports effective execution capability. Stable IDs, real claims and explicit unknown-result reconciliation apply to the same HTTP/MCP handlers.

Read the [planning contract](docs/WORK_PLANNING.md), [automation protocol](docs/WORK_AUTOMATION.md), [reference HTTP executor](examples/work-executor/README.md), [performance evidence](docs/PERFORMANCE.md) and [0.2.8 changelog](CHANGELOG.md#028---2026-11-14). Upgrading does not configure an executor or enable event automation. An adapter success does not automatically complete a work item or release an Agent claim. Selected-action tokens need an explicit execution grant; existing all-current-and-future-action tokens keep their documented all-mode behavior.

### Included from 0.2.7

Schedules create independent daily, weekday, weekly or monthly items with an explicit timezone, date previews, pause/resume and occurrence receipts. Today/Overdue use real business dates and deadlines. Existing schedules retain their saved configuration; the upgrade does not invent dates or a production synchronization command. See [recurring work](docs/WORK_SCHEDULES.md).

### Included from 0.2.5

- **① User experience.** Configure MCP workflow guidance and multi-Agent collaboration in **Admin → Data sources and MCP → MCP and access tokens**. The Owner can save two independent switches for all spaces; members can view their values. Saves take effect for subsequent requests and survive restarts without editing Docker variables. Drafts survive failed saves, conflicts and uncertain responses; open Work views refresh collaboration state without replacing item drafts.
- **② Developer experience.** Reuse the existing settings row and request transaction with an independent MCP configuration revision. SQLite/PostgreSQL migration **019** preserves existing data. Saved webpage values take priority over startup defaults; unsaved settings retain the original CLI/environment behavior. Cookie Owner authorization, CSRF and atomic version checks apply.
- **③ AI Agent experience.** Existing token grants remain intact. The 55-tool catalog from 0.2.5 has since expanded; current card inputs follow the 0.3.0 contract above. `space_current` and collaboration reads reflect saved settings on subsequent calls. Workflow guidance and claim coordination remain independent; disabling coordination preserves outstanding claim protection and cleanup.

Use the webpage for normal configuration. Startup flags remain optional defaults until a webpage save; the saved values also take priority over Compose's default `false`. See [MCP settings and API behavior](docs/INTEGRATIONS.md#optional-workflow-guidance-and-module-state), the [0.2.5 changelog](CHANGELOG.md#025---2026-11-14) and [upgrade/recovery guidance](#keep-data-and-stop-safely).

### Included from 0.2.4

- **① User experience.** See who currently owns a work item, the declared Agent/session, recent contact, progress and structured handoff. Add a human note without impersonating an Agent. Resolve a claim only after checking external operations; preserve open drafts while collaboration information changes. The board remains usable at the four supported desktop sizes.
- **② Developer experience.** Add optional, transactional work sessions, expiring claims with monotonic generations, append-only events and operation receipts. Revision checks and claim checks apply together across HTTP/MCP. Heartbeats leave business revisions/timestamps unchanged. SQLite/PostgreSQL migration **018** preserves existing work and tokens.
- **③ AI Agent experience.** Independent sessions can share an existing token while coordinating through nine self-describing MCP tools. Register, read, acquire, report progress, renew, hand off and resume with stable operation IDs. The server rejects conflicting or late item writes; no extra Skill, automatic Agent scheduler or token per Agent is required.

The existing `space_current.contextVersion=1` contract is retained; collaboration reports its own version.

Enable collaboration in **MCP and access tokens**. It defaults off and is independent of workflow guidance. Before the first webpage save, `LINGSHU_MCP_COLLABORATION_ENABLED` / `--mcp-collaboration-enabled` supplies the startup default. Enabling it requires adapted MCP/Bearer clients to supply session/claim context for item mutations. Turning it off prevents new sessions/claims while retaining unresolved-claim protection and cleanup. Existing credentials keep their grants; the 0.6.0 catalog has **104 tools, including 67 work tools**. Refresh Gate definitions when upgrading from an older Home version; pass Home session IDs inside tool arguments, not Gate routing `session_id`. Changing these webpage switches does not change tool schemas or require catalog publication. See the [collaboration contract](docs/WORK_COLLABORATION.md) and [0.2.4 changelog](CHANGELOG.md#024---2026-11-14).

### Included from 0.2.3

Default opening space lives in **Admin → My profile → Browsing preferences**; the header retains quick space switching. Browser/account preferences save independently of profile drafts. Workflow guidance distinguishes unfinished iterations from new deliveries: keep completed/canceled items closed and create a new item for a later version or acceptance scope, referencing the real predecessor. Reopening is reserved for an explicitly requested correction of the same delivery. See the [0.2.3 changelog](CHANGELOG.md#023---2026-11-14).

### Included from 0.2.2

Home, Library, Work and administration retain the shared header: module navigation and context on the left, search and page actions on the right, followed by space selection and the account menu. Bulk operations and form saves remain with their content. Home uses **Page options (More) → Adjust layout / Click statistics**; signed-in users choose **Account menu → Dark appearance** on Home or Work, while visitors and layout previews use **Page options**. Library and administration remain light. See the [0.2.2 changelog](CHANGELOG.md#022---2026-11-13).

### Included from 0.2.1

- **Use consistent left-side navigation.** Home, Library and Work stay in the same position across the homepage, library, board and administration. Work search joins the view switch and actions in the header.
- **Choose which modules to enable.** A signed-in Owner can switch Library and Work off in **Site settings → Modules**; both default on. Disabling a module blocks its HTTP/MCP operations while preserving records, files and associations. Reopening it reuses the same data and tokens; open editors retain their drafts if another session disables access.
- **See when work changed.** Cards and lists show update times. Details show creation/update times and a paginated timeline of actual changes, with the actor, source and concise change summaries. Existing items retain their timestamps; earlier activity is not reconstructed.
- **Keep creation and editing predictable.** New items inherit their selected project and status and become visible after saving. Scope changes protect unsaved drafts, success confirmations disappear automatically, and the status drawer keeps its header and save footer visible while long lists scroll.
- **Enable MCP workflow guidance when needed.** Use the MCP settings page for registration and handoff guidance; it defaults off and remains independent of module availability and permissions. `LINGSHU_MCP_WORKFLOW_ENABLED` / `--mcp-workflow-enabled` supplies the default only before a webpage save. Agents obtain current capabilities and guidance through `space_current`, without extra Skills or replacement tokens. After replacing Home, compare the running server and published gateway definitions, then refresh cached metadata when they differ. Version 0.2.3 updates workflow descriptions without changing token grants or tool inputs.

Since 0.2.5, save workflow guidance in **MCP and access tokens** for immediate, persistent changes. Changing startup defaults before the first webpage save still requires a binary restart or container recreation. Once saved, database values control the settings and changed environment variables do not override them. See [MCP workflow guidance](docs/INTEGRATIONS.md#optional-workflow-guidance-and-module-state).

See the [0.2.1 changelog](CHANGELOG.md#021---2026-11-13), [work board guide](docs/WORK_ITEMS.md) and [upgrade guidance](#keep-data-and-stop-safely). Version 0.2.1 introduced SQLite/PostgreSQL migrations **016–017**. Keep a consistent pre-upgrade backup; returning to 0.2.0 or earlier requires a matching backup.

### Included from 0.2.0

Dynamic workflow states retain stable IDs, semantic types, descriptions, ordering and a default; removing an occupied state atomically moves its active and archived items to the selected destination. Access tokens remain editable without replacing their secret, support **Never expires** and **All permissions** (including future business actions within existing space/source and account limits, excluding explicit service attestation), and can be deleted after revocation. Existing tokens keep their selected permissions and expiry.

The 0.2.0 catalog originally included 46 tools and twelve work tools; the current catalog adds the collaboration tools, and navigation's **View all** continues to occupy one card slot beside bookmark previews. Version 0.2.0 introduced migrations **014–015** for dynamic states and token management; these remain part of the upgrade chain. See the [0.2.0 changelog](CHANGELOG.md#020---2026-11-13) and [token guide](docs/INTEGRATIONS.md).

### Included from 0.1.1

Library/Work navigation, the account menu, browser-scoped light/dark choice and private account avatars remain available. Avatar changes retain their revision checks and account-only access. See the [profile guide](docs/USER_GUIDE.md#my-profile-and-browser-sessions) and [0.1.1 changelog](CHANGELOG.md#011---2026-11-13).

### Included from 0.1.0

The work board, project grouping, resource references, archive/restore, revision-checked edits and ten scoped HTTP/MCP work operations remain available. Open **Work** in the left-side navigation. Work items remain private working data for signed-in space editors; existing tokens keep their grants. See the [work board guide](docs/WORK_ITEMS.md) and [0.1.0 changelog](CHANGELOG.md#010---2026-11-13).

### Included from 0.0.11

Homepage bookmark deletion, cross-category card dragging and atomic navigation editing retain their explicit draft Save/Cancel behavior. Original document files are preserved when a bookmark is deleted. See the [0.0.11 changelog](CHANGELOG.md#0011---2026-11-13).

### Included from 0.0.10

Homepage category/bookmark creation, document-directory write checks, Library click counting, component source selection and direct PostgreSQL setup remain available. Existing bookmark usage notes, source permissions and saved page bindings retain their behavior. See the [0.0.10 changelog](CHANGELOG.md#0010---2026-11-04).

### Included from 0.0.9

Space-scoped MCP tools can use the current PAT’s bound space. Use `space_current` for its identity, `document_sources_list` to discover permitted document directories and `documents_list` for the documents. Writes retain their scope and revision checks. See the [0.0.9 changelog](CHANGELOG.md#009---2026-11-04) and [MCP connection instructions](docs/INTEGRATIONS.md#mcp-transport).

### Included from 0.0.8

Persistent page chrome remains available. Enabled custom headers and footers remain visible around the scrolling content, while space selection belongs to the shared header tools on the right. Editing retains explicit saves, Undo/Redo and unsaved-draft protection. Existing visibility settings remain authoritative. See the [0.0.8 changelog](CHANGELOG.md#008---2026-10-29).

### Included from 0.0.7

Homepage category/link editing, stable-ID drag ordering, atomic `navigation_get` / `navigation_batch_edit` maintenance and UTC link click statistics remain available. Open **Page options → Click statistics** for usage analysis or **Page options → Adjust layout** for the page composer. The read-only `navigation_click_stats` MCP tool retains its permissions and recording-baseline contract; this update does not reset or fabricate counts. See the [0.0.7 changelog](CHANGELOG.md#007---2026-10-29) and [click-statistics contract](docs/API.md#link-click-statistics).

### Included from 0.0.6

Composable document heatmaps/calendars, login retention and My profile, management-list drafts, searchable category folders, and first-run SQLite/PostgreSQL selection remain available. Existing page arrangements and login policies are preserved. See the [0.0.6 changelog](CHANGELOG.md#006---2026-10-27) for their original release and migration 009/010 details.

### Included from 0.0.5

Version 0.0.5 introduced a file-backed document library and optional HTTPS while retaining the existing navigation homepage and deployment defaults:

- **One library for bookmarks and Markdown**: source/folder filters, content search, safe previews, original-file editing, tags and bookmark relations.
- **Existing directories, kept in place**: connect several non-overlapping Docker/host folders to one personal or shared space. Each directory has one managing space, starts read-only, and can explicitly permit original-file writes or become the default new-file destination.
- **Conflict checks and recovery**: preserve drafts on external-edit conflicts, retain previous bodies before overwrites/deletions, and keep metadata when a mount disappears. Shared documents require explicit publication of a frozen body/attachment snapshot.
- **Agent usage context**: optional bookmark `contextMarkdown`, revision-checked updates, and document HTTP/MCP operations with explicit read/write scopes. Existing tokens gain no new permissions.
- **Direct HTTPS or reverse-proxy TLS**: configure a matching certificate/key pair, verify certificates normally, and keep NAS transport and encryption at rest separate from application HTTPS.
- **Compatible Docker/Unraid upgrades**: reuse existing appdata and HTTP settings; add document roots, mounts and TLS only when needed. The template includes optional advanced fields and documented multi-directory setup.

Docker/Unraid `latest` follows the highest verified stable release; exact version tags remain available. See the [0.0.5 changelog](CHANGELOG.md#005---2026-10-25), [document-library guide](docs/DOCUMENT_LIBRARY.md), [transport encryption](docs/TRANSPORT_SECURITY.md) and [upgrade guidance below](#keep-data-and-stop-safely).

The existing 120 offline icons, navigation batches, LAN/custom-port lookup, startup-space preferences and component-content controls remain available. Page drafts keep up to 60 history steps and are persisted with an explicit save.

### One-time setup language

A new instance determines its language once. An explicit `--language en|zh-CN` or `LINGSHU_LANGUAGE` saves that choice before setup. After storage is ready, an instance without a configured language asks for English or Simplified Chinese; confirming saves it before opening the setup form. Setup, sign-in, Home, Admin and optional example bookmarks then use the same language. The example collection has a preview and no separate language selector.

The saved language survives restarts. A conflicting valid startup value is logged and ignored; it does not switch the instance or stop the service. Existing initialized installations keep the language supplied when they first upgrade, or their previous `zh-CN` default when none is supplied, without reopening language selection. Migration **`007_instance_language.sql`** was introduced in 0.0.2; a direct upgrade from 0.0.1 still requires a database/key backup and the original startup language. See [language operation](docs/USER_GUIDE.md#choose-the-instance-language) and [storage](docs/STORAGE.md).

Version 0.0.2 restores the spacing around shared form notices and explains the five built-in component data formats in the source editor. A data source uses an installed format; adding a new format requires application development.

## Quick start

These instructions target **[0.6.0](VERSION)** and **Linux amd64 (x86-64)**. Use **[Release v0.6.0](https://github.com/zhigege666/Lingshu-Home/releases/tag/v0.6.0)** for the Linux executable, Docker image archive, source and checksums. Choose one installation below; all support embedded SQLite without an external database or other Home service. A new unconfigured instance confirms its storage choice in the browser.

### Docker image

Run the latest published stable image with Docker:

```bash
docker run -d --name lingshu-home \
  --restart unless-stopped \
  --stop-timeout 30 \
  --security-opt no-new-privileges:true \
  --cap-drop ALL \
  -p 127.0.0.1:5180:8080 \
  -e LINGSHU_LANGUAGE=en \
  -v lingshu-home-data:/data \
  ghcr.io/zhigege666/lingshu-home:latest
```

`latest` follows the highest verified stable release; prereleases are excluded. To stay on this specific release, use `ghcr.io/zhigege666/lingshu-home:0.6.0` instead. A moving tag does not update a running container: review the release notes, back up data, then pull and recreate it to upgrade.

Open **http://127.0.0.1:5180** on the Docker host. The named volume `lingshu-home-data` retains the database, saved storage selection, instance keys and assets when the container is replaced. The image runs as UID/GID `10001:10001`; a custom bind mount at `/data` must be writable by that identity. To check startup, run `docker logs --tail=100 lingshu-home`.

### Linux amd64 release

Download `Lingshu-Home-0.6.0-linux-amd64.tar.gz` from the release, then extract and run it from its directory. Go and Node.js are not required:

```bash
tar -xzf Lingshu-Home-0.6.0-linux-amd64.tar.gz
cd Lingshu-Home-0.6.0-linux-amd64
./lingshu-home --language en --data-dir "$HOME/.local/share/lingshu-home"
```

Open **http://127.0.0.1:5180** on that computer. Leave the terminal open while using the service. The command keeps persistence outside the versioned release directory; reuse that data path after upgrading. Keep `web/dist` and `VERSION` beside the executable as supplied, and start from the extracted directory unless you explicitly configure their paths. Use `./lingshu-home -help` for server options.

Both examples bind access to the host's loopback address. For another computer, configure the published interface or an HTTPS reverse proxy and use that deployment address. An HTTPS reverse proxy supplies TLS; set `LINGSHU_SECURE_COOKIES=true` for that deployment. Alternatively, Home can serve HTTPS directly when both TLS certificate/key paths are configured; direct TLS automatically uses Secure cookies. The cookie setting alone does not enable a TLS listener. See [transport encryption](docs/TRANSPORT_SECURITY.md).

### Unraid

Use the [Unraid template and installation guide](docs/UNRAID.md) for Docker Manager or Community Applications. The template maps host port `5180` to container port `8080`, keeps data at `/mnt/user/appdata/lingshu-home`, and explicitly runs as `99:100` for that appdata directory. It uses `latest` for stable releases. Existing installations pinned to an exact version need a one-time Repository change to follow `latest`; a catalog template update does not change an installed container. Optional document roots and TLS settings can be added through Edit when needed. The guide covers language, setup, backups, updates, version pinning and manual template installation.

### First-run setup

A new instance without explicit or saved storage first asks for **SQLite** or **PostgreSQL**. SQLite needs no separate database service. For PostgreSQL, enter the connection fields and TLS mode, then validate and save. A separate connection test is optional and does not write application tables or save credentials. Saving always revalidates the target before initialization. Existing valid SQLite instances and explicit/saved targets continue without a storage prompt. See [storage selection and recovery](docs/STORAGE.md#first-run-storage-setup).

The commands above explicitly choose English. After storage is ready, setup uses that language; if none was supplied, first select English or 简体中文 and confirm. A successful confirmation saves the choice before the account form opens; an existing saved choice skips this page.

1. Enter a site name and choose an access mode. **Public browsing** (`public_read`) is the default: visitors can read published shared content, while maintenance requires an Owner. Personal spaces remain private.
2. Create the Owner in modes requiring an account. Home has no default administrator username or password. Usernames use 3–40 ASCII letters, digits, `.`, `_` or `-`; passwords contain 10–128 characters. The display name is optional. **Open editing** can run without an account; enable **Also create an administrator (optional)** to create an Owner during the same setup.
3. To start with examples, enable **Add example bookmarks** and expand **Preview the websites to add** if needed. The collection automatically matches the saved instance language; there is no separate language selector. Examples are off by default and are added only to the shared space.
4. Select **Create my Home**. A newly created Owner is signed in using the selected **Login retention**; its initial UI default is 30 idle days. Open editing and Public browsing start on the shared space, whether or not examples were selected.
5. On an editable empty homepage, use **Add your first link** or **Import browser bookmarks** to open the corresponding admin workflow. **Admin** also provides link/category management, import/export and homepage settings.

Setup, sign-in, the homepage, Admin and the optional example bookmarks share the saved instance language. It remains fixed across restarts and cannot be switched in the UI. Home does not import personal browser data automatically. The last successfully loaded space is remembered per account and browser; **Admin → My profile → Browsing preferences → Default opening space** can instead select a fixed accessible space. A successful manual choice in the current tab takes priority. Preferences do not synchronize across devices.

### Keep data and stop safely

For the Docker command above, use `docker stop lingshu-home` and `docker start lingshu-home`; its stop timeout is 30 seconds. For the Linux foreground process, press `Ctrl+C` and wait for it to exit. Neither procedure requires deleting data.

**Upgrade from 0.5.0 to 0.6.0**

Keep the current storage and mounts. There is no database migration. Refresh the existing `project_memory_propose` definition in Gate. Enable the [delivery verifier](docs/INTEGRATIONS.md#delivery-verification) only for a known project. Check project queries and one verified delivery. To disable it, unset the path and restart. Pause writes before rolling back. Reverting the image leaves saved records in place.

**Upgrade from 0.4.0 to 0.5.0**

Back up the database, data directory, keys, configuration and mounted originals together. Keep the existing mounts. This release adds no database migration. Refresh gateway tool definitions, then check project queries and evidence links. Before rollback, pause writes and preserve post-upgrade data. Running 0.4.0 again leaves accepted changes in place. To undo those changes, restore the database and originals from the same snapshot.

**Upgrade from 0.3.2 to 0.4.0**

1. **Back up.** Pause Agents, clients and external file edits. Stop Home and retain the 0.3.2 image or executable. Back up the complete database (including external PostgreSQL if used), data directory, saved storage selection, instance keys, document history, deployment settings, mounted Markdown originals and attachments as one consistent set.
2. **Upgrade and verify.** Start 0.4.0 with the existing configuration and mounts. SQLite and PostgreSQL apply [migration 024](docs/STORAGE.md#project-memory-migration-024) on startup. It adds a table and index for the inbox without changing mounted files. The database holds suggestions and outcomes. Accepted entries live in project Markdown. Check the running version, existing Library and Work data and authenticated Home `tools/list` (104 tools). Refresh Gate and client definitions, then verify the intended grants.
3. **Roll back to 0.3.2 if needed.** Stop Home and preserve newer data and files separately. Restore the complete matching pre-024 backup, including the mounted originals, then restart 0.3.2. The older application rejects migration 024. Changing only the image tag cannot restore the data. Never edit the migration ledger.

**Upgrades from 0.2.8 or earlier** also apply SQLite/PostgreSQL migration 023, introduced in 0.3.0. It replaces actual card IDs with instance-wide short IDs. It migrates structured references and preserves card content, relationships, history and visible order. Old long-ID/`W-n` card links and old creation inputs are retired; new item creates use `requestId`. Reload clients and refresh Gate tool definitions after upgrading. Previously sent execution snapshots remain historical evidence; reconcile unknown operations instead of rewriting and blindly replaying old requests. Other resource IDs, schedules, sessions, claims and token grants retain their meaning; migration does not re-dispatch executions or release claims. Earlier missing migrations, including 019–022, still run in order. Upgrade work and temporary disk use grow with existing data. Reuse existing data, keys, database, mounts, runtime identity, language and HTTP/TLS settings; no new service or mount is required and providers are not converted.

An unpublished build that already applied `008_session_retention.sql` has a narrowly checked [compatibility bridge](docs/STORAGE.md#compatibility-with-an-unpublished-session-migration) to the official 008/009/010 sequence. Only its exact known ledger/schema is accepted; keep that build's own matching backup and do not renumber migrations manually.

Pull the selected image and recreate the container with the existing settings. A container restart alone does not install a new image. In Unraid, use the installed container's update action and retain its saved mappings. New optional template fields may not appear in that saved configuration; check and add the needed variables when enabling a feature. Add document Paths/root allowlist or the certificate mount/TLS pair only when enabling those features. The source Compose deployment below uses its own project-scoped `home-data` volume; switching installation methods does not move data automatically.

Returning from 0.4.0 to 0.2.8 or earlier requires the matching complete pre-023 database/data, keys and deployment configuration. Stop Home, retain a separate backup of newer data, restore that matching set, then start the older image. Older applications do not recognize migration 023 or the new card identifiers. Changing only the image tag, deleting migration records, dropping columns or fabricating an old-ID mapping is not a supported rollback. Disabling collaboration is a feature setting, not a database downgrade; it keeps outstanding claims protected until cleanup. Restoring Home does not stop external Agent processes or undo changes to mounted Markdown originals; check those separately. See [storage and recovery](docs/STORAGE.md).

For everyday operation, see the **[English user guide](docs/USER_GUIDE.md)** or **[中文使用手册](docs/USER_GUIDE.zh-CN.md)**. They cover accounts, link maintenance, bookmark and icon import, visual editing, themes, category linking, page content, language, integrations and recovery.

## Features

### Composable document activity

In **Page options → Adjust layout → Add → Document activity**, add Document heatmap, Heatmap and records or Document calendar as often as needed. The admin layout editor offers the same presets and controls. Width, content/fixed height, positioning and locking use the existing 24-column layout; themes and navigation records remain independent. My edits shows activity attributed to the current account, while Library changes also includes authorized external observations. Selecting a day opens its records and links to the corresponding document in Library. See [counting, permissions, component settings and Agent access](docs/DOCUMENT_ACTIVITY.md).

### File-backed document library and HTTPS

Since 0.0.5, **Library** is available beside Home: bookmarks with optional Markdown usage notes, and existing file-backed Markdown directories with reading/editing, source/folder filters, content search, tags, bookmark relations, conflict checks and recovery history. **Admin → Document directories** connects multiple directories to one space; a directory has one managing space. Connections default to read-only and new files remain unpublished until explicitly published.

Configure the container-directory allowlist with `LINGSHU_DOCUMENT_ROOTS='["/documents/notes","/documents/projects"]'` and mount the existing host directories separately from `/data`. [compose.documents.yaml](compose.documents.yaml) supplies a two-directory example without creating missing host paths. See the [complete document-library guide](docs/DOCUMENT_LIBRARY.md) for Docker/Unraid setup, ownership, API/MCP, source restrictions, backup and migration **008**. The **0.6.0** image and Linux release retain these library and HTTPS features. The supplied Compose files build the matching source checkout; image installations can add the same mounts and environment settings to their existing deployment.

Optional direct HTTPS uses `LINGSHU_TLS_CERT_FILE` and `LINGSHU_TLS_KEY_FILE`; configure both or neither. Invalid certificates fail startup without falling back to HTTP. [compose.tls.yaml](compose.tls.yaml) and the [transport encryption guide](docs/TRANSPORT_SECURITY.md) cover direct TLS and reverse proxies. `LINGSHU_SECURE_COOKIES` still controls cookie transport and does not itself turn on HTTPS. A network-mounted NAS needs its own encrypted transport; raw Markdown stays compatible with external editors.

The following features are also included:

| Area | Capability |
| --- | --- |
| Frontend | React + TypeScript + Vite; built-in admin using public MIT-licensed REUI components |
| Backend | Go HTTP service; one service serves the built frontend, API, and MCP |
| Storage | First-run SQLite/external PostgreSQL selection, explicit deployment configuration and recovery of the selected target; versioned migrations for both |
| Navigation | Categories and nested folders, links, tags, favorites, multiple URLs per project, sorting, search, and JSON/HTML export |
| Admin | Shared space/account controls, separate space settings, 25/50/100-row tables and atomic category/link drafts with conflict recovery |
| Account | Persistent private avatars and display names, current-password-verified password changes, configurable login retention and browser-session revocation |
| Bookmarks | Chrome/Netscape HTML file preview and import, folder hierarchy, duplicate handling, and limits |
| Homepage | Per-category bookmark previews and searchable folders; compact toolbar; cards/directory; light/dark/system; density; category navigation at top/left/right/bottom/hidden, with icon + text/icons/text and tree/flat modes |
| Composition | Dedicated homepage editor with component library/layers, selectable canvas and inspector; add, duplicate, hide, remove, move, resize and lock components in fixed regions or a 24-column grid |
| Document activity | Repeatable heatmap, heatmap with records and month presets; per-instance filters, explicit date groups and authorized HTTP/MCP history |
| Themes | Classic and iOS inspired page themes; independent icon + text, minimal text and app-icon presentation per navigation/favorites component |
| Page content | Visually select all six header/footer alignment slots; edit text, links and removable branding in the same page draft; one explicit save/cancel/restore flow |
| Icons | 120 searchable offline Lucide icons in eight groups, space-scoped libraries or image import, and default-on automatic website icons with a server cache and per-link manual override |
| Branding | Shared jade folded-house SVG; SVG/PNG browser-tab icons and a 180 px touch icon |
| Language | Instance-wide English or Simplified Chinese, selected once before setup and retained across restarts; example bookmarks match it |
| Access | Four modes; Owner/Member accounts, optional registration, private personal spaces, and shared spaces |
| Integrations | Typed external pushes and HTTP JSON polling; ICS calendar, Open-Meteo weather, metrics/status components, GitHub Traffic, scoped tokens and MCP |
| Component import | Public or reachable LAN HTTP/HTTPS URL and JSON template preview, including custom ports; compatible local-source binding and explicit draft save; installed built-in renderers only |
| Distribution | Linux amd64 executable and Docker image; native Windows and macOS clients remain planned |

The navigation area remains the main content. Wide layouts target 2560 × 1440, with a compact search field and a responsive flow on smaller screens. Demo links are optional during setup; Home does not import personal browser data automatically.

## Screenshots

Historical `0.1.0-dev.1` development browser captures at 2560 × 1440, using [public demo bookmarks](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/tests/fixtures/demo-bookmarks.html). These views follow a real save and full document reload during acceptance; the original demo configuration was restored afterward. Existing Chinese category/bookmark text in the English interface is retained user content. See the [screenshot record](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/assets/screenshots/README.md) for capture states and mobile examples.

### iOS inspired theme · English interface

![Lingshu-Home English homepage with the built-in iOS inspired theme and app-icon navigation](https://raw.githubusercontent.com/zhigege666/Lingshu-Home/v0.0.1/assets/screenshots/home-ios-en-2k.png)

### Classic theme · English interface

![Lingshu-Home English homepage with the Classic theme, grouped navigation cards and favorites](https://raw.githubusercontent.com/zhigege666/Lingshu-Home/v0.0.1/assets/screenshots/home-brand-en-2k.png)

Editor captures currently available in the [screenshot record](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/assets/screenshots/README.md) use the Chinese interface and are labelled accordingly. For English editing instructions, see the [user guide](docs/USER_GUIDE.md).

Other language and mobile captures: [Chinese iOS theme](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/assets/screenshots/home-ios-zh-CN-2k.png) · [390 px mobile editing canvas](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/assets/screenshots/home-editor-mobile-zh-CN-390.png).

Earlier Classic, admin and preview captures remain available as historical examples in the [screenshot record](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/assets/screenshots/README.md).

## Build from source

The commands in this section require a source checkout, not the extracted Linux executable bundle. Get the release source with Git:

```bash
git clone --branch v0.6.0 --depth 1 https://github.com/zhigege666/Lingshu-Home.git
cd Lingshu-Home
```

That checkout pins **0.6.0**, including optional Git and WXP delivery verification, automatic evidence discovery, project memory, the AI memory inbox, compact work cards, centered dialogs, consistent work navigation, the reusable test catalog, work query/mutation optimizations, short card IDs, request-key creation recovery, planning and execution tools, recurring work, date filters, optional Agent sessions/claims/handoffs, profile-based browser preferences, iteration-aware MCP guidance, unified application headers, optional Library/Work modules and work activity history. Dynamic states, editable access tokens, resource references, account features, Library and HTTPS remain included.

### Build a Docker image from the checkout

With Docker and the Compose plugin installed, build and start, then choose storage in the browser:

```bash
LINGSHU_LANGUAGE=en docker compose up -d --build
```

Open **http://127.0.0.1:5180** on the Docker host. This Compose file builds `lingshu-home:local`, publishes container port `8080` only on host loopback port `5180`, and mounts its project-scoped `home-data` volume at `/data`. Both Compose files allow 30 seconds for shutdown. Keep the same project identity and volume for later starts.

To use an existing PostgreSQL server, create a dedicated Home database with permission to apply its migrations and supply a connection URL reachable from the container:

```bash
export LINGSHU_DATABASE_URL='postgres://home_user:replace_me@db.example:5432/lingshu_home?sslmode=require'
LINGSHU_LANGUAGE=en docker compose -f compose.postgres.yaml up -d --build
```

Use the PostgreSQL file on its own and retain its private database environment on later commands. It does not create a PostgreSQL server and still needs the data volume for instance keys. Selecting another provider does not migrate existing data. See [storage and backup instructions](docs/STORAGE.md).

Imported icons and website caches live in the selected database; no separate upload volume is required. Migration **`005_auto_icons.sql`** stores automatic-icon settings, link intent and bounded pending work; **`006_network_routing.sql`** stores default-on browser route selection and server proxy configuration for both providers. Existing icons, ordinary additional links and earlier migration checksums are preserved. Returning to a binary that predates an applied migration requires its matching database/key backup, not just replacing the executable or image.

Version 0.0.2 applies **`007_instance_language.sql`** to both providers, storing the fixed instance language. Its Compose files and development helper leave an omitted language unset, so a new instance can ask for it in the first-run page.

Builds use pinned dependencies and base image digests. `NODE_IMAGE`, `GO_IMAGE`, `RUNTIME_IMAGE`, and `GOPROXY` build arguments can select a reachable mirror while retaining verified image digests.

### Build and run locally

Build prerequisites: **Go 1.26.8**, **Node.js 24.19.0 with npm**, and **Python 3.10+**.

```bash
python3 scripts/dev.py build
python3 scripts/dev.py start --language en
python3 scripts/dev.py status
```

Open **http://127.0.0.1:5180**. The build includes the frontend, a Go server binary, and original dependency license notices. The helper's default persistent directory is `data/` in the checkout.

```bash
python3 scripts/dev.py stop
# Foreground alternative:
python3 scripts/dev.py run --listen 127.0.0.1:5180 --language en
```

The background helper is for Linux development and identifies the process it started before stopping it. It does not install a system service. `LINGSHU_GO`, `LINGSHU_NODE`, and `LINGSHU_NPM` can point to portable toolchains. For frontend development, run the API on `127.0.0.1:5180`, then run `npm run dev` in `web/`; Vite proxies application API requests to that service.

### Runtime configuration and language

These options apply to **0.6.0**. A new instance can choose its language once at startup or on the first-run page; a saved choice takes precedence.

| Variable | Default / meaning |
| --- | --- |
| `LINGSHU_LISTEN` | Standalone server: `127.0.0.1:5180`; supplied image: `0.0.0.0:8080` |
| `LINGSHU_DATA_DIR` | Storage configuration, SQLite and instance keys; default `data/`, or `/data` in the image |
| `LINGSHU_STORAGE_PROVIDER` | Explicit `sqlite` or `postgres`; otherwise reuse saved/legacy storage or show first-run selection |
| `LINGSHU_DATABASE_URL` | PostgreSQL connection string; required for `postgres` |
| `LINGSHU_WEB_DIR` | Built frontend directory; standalone `web/dist`, image `/app/wwwroot` |
| `LINGSHU_VERSION_FILE` | Product `VERSION` file; `/app/VERSION` in the image |
| `LINGSHU_LANGUAGE` | `zh-CN` or `en` for an instance without a saved language; omitted/empty asks once during first setup; a saved language takes precedence |
| `LINGSHU_SECURE_COOKIES` | Whether browser cookies require HTTPS; default `false` for local HTTP |
| `LINGSHU_DOCUMENT_ROOTS` | JSON array of absolute allowed document roots; default `[]` disables filesystem access |
| `LINGSHU_MEMORY_DELIVERY_FILE` | Optional absolute path to private [delivery verification settings](docs/INTEGRATIONS.md#delivery-verification). Disabled when unset. |
| `LINGSHU_MCP_WORKFLOW_ENABLED` | Workflow default before the first webpage save; default `false`. CLI overrides environment; saved webpage values override both |
| `LINGSHU_MCP_COLLABORATION_ENABLED` | Collaboration default before the first webpage save; default `false`. CLI overrides environment; saved webpage values override both. Existing claims remain protected when disabled |
| `LINGSHU_TLS_CERT_FILE` | PEM certificate-chain path; empty by default, configure with the private-key path |
| `LINGSHU_TLS_KEY_FILE` | Matching PEM private-key path; empty by default; direct TLS requires both paths |

The quick-start Docker command selects its language with `-e LINGSHU_LANGUAGE=en`. The release executable accepts `./lingshu-home --language en`; the source-built binary accepts `./dist/lingshu-home --language en`. For an instance without a saved language, explicit flags take precedence over environment values. The accepted nonempty values are `en` and `zh-CN`; omission or an empty value leaves a new instance's choice to the first-run page.

Once saved, the language is fixed for that database. Changing a startup parameter or container environment does not replace it: Home logs a warning for a conflicting valid value and keeps running in the saved language. There is no later UI switch or automatic browser-language override. Existing names and custom text stay unchanged; new default spaces/pages and optional starter links follow the saved language. Before upgrading an initialized 0.0.1 instance, keep its original language in the startup configuration, especially `en` for an English instance. The first 0.0.2 start saves that value; without one it uses the old `zh-CN` default. [Language operation](docs/USER_GUIDE.md#choose-the-instance-language).

## Access modes

| Mode | Viewing | Maintenance |
| --- | --- | --- |
| `open_edit` | Published shared content without sign-in | Anonymous maintenance of that content; creating an Owner is optional |
| `public_read` | Published shared content without sign-in | Owner sign-in to maintain shared content and their own personal space |
| `private_single` | Owner sign-in required | One Owner maintains the instance |
| `private_multi` | Account sign-in required | Members maintain their own personal space; the Owner manages accounts and shared content |

Writing document originals always requires a signed-in account and the applicable space/directory permissions. `open_edit` does not allow anonymous server-file writes.

`public_read` is the initial setup default. Self-registration is a separate option, off by default and available only in multi-user mode. An Owner cannot open another user's personal space. Personal spaces remain private when modes change; mode changes revoke existing authorization sessions and tokens.

Browser writes use session-bound CSRF protection. Integration credentials and scoped personal access tokens require an account even when navigation allows anonymous maintenance. Starting without an account does not create an unrestricted anonymous MCP or credential-management endpoint.

## Data sources, panels, and themes

The composition model is **data sources + display components + layout and themes**. The local navigation dataset is authoritative application data. Removing a panel, changing a preset, or moving category tabs preserves links and categories.

The two bundled page themes are **Classic** (`builtin/dashboard`) and **iOS inspired** (`builtin/ios`). Switching a theme changes its ID while preserving the page's sources, components, placements, custom content and appearance settings. This differs from applying a layout preset, which explicitly replaces the draft's component arrangement. Navigation and favorites each choose **Cards / Directory** independently from **Theme default / Icon + text / Minimal text / App icons**. An omitted `linkAppearance` follows the theme; an explicit choice stays in place when switching themes.

Select **Page options → Adjust layout** on an editable homepage to enter its dedicated workspace. The ordinary header is replaced by an editing toolbar; the left rail contains **Layers** and **Add**, the center is the live canvas, and the right rail edits the selected page, component or header/footer slot. Smaller editor windows use drawers. Add search, category navigation, favorites, navigation, document activity, GitHub Traffic, calendar, weather, metrics or service status. Document activity uses the built-in local activity binding; external data components require a compatible configured source. Components can be duplicated, hidden, removed, reordered or rebound to an appropriate source. Components can use fixed regions or a 24-column grid. Dragging, size controls, content height and locks adjust presentation without changing link ownership; narrowing the browser does not overwrite desktop coordinates.

Category navigation is itself a component. It can occupy top, left, right, bottom or hidden placement and supports icon + text, icons only or text only, tree/flat presentation, counts and folding. Search/category/link components connect through friendly interaction groups. In ordinary browsing, folding is a page/component-specific browser-tab preference. During editing, whole-panel folding changes only the draft default.

All six header/footer slots can be selected on the canvas, including empty slots, and edited in the same inspector. Add or move plain text, HTTP/HTTPS links and built-in branding between left, center and right. The editor validates every slot, including disabled areas, and locates an invalid item before submitting. **Save page** writes the complete draft with a revision check; **Preview**, **Restore** and **Cancel** do not save it. The normal header returns in preview; account and management controls remain owned by Home. The default branding appears in the footer's right slot and can be moved or removed.

The admin retains an alternative form-based page editor, including exact placement fields and **Preview homepage** at 2560 × 1440, 1920 × 1080, 1600 × 900 or 2560 × 1080. Both preview paths render authorized source projections; they do not trigger upstream synchronization or invent missing data. [Homepage editing, preview and page content](docs/USER_GUIDE.md#5-arrange-the-homepage).

Link/category pagination limits mounted rows while retaining the current authorized snapshot in the browser; it is not server-side pagination. Homepage viewing controls remain temporary, while link stars and explicit page saves persist their corresponding data. [Persistence behavior](docs/USER_GUIDE.md#know-which-controls-save-data).

The component/source iteration adds a [public template import and data contract](docs/COMPONENTS.md). A template can configure an installed renderer; it does not execute a webpage or install remote JavaScript. Calendar, weather, metric and status sources keep one bounded latest snapshot, and an empty polling schedule has no periodic wakeup. Chinese and English setup packs contain different curated links; Setup chooses the matching collection automatically from the saved instance language.

**Page options → Adjust layout → Add → Dashboard presets** provides Personal overview, Service operations and Data summary layouts. Choose compatible existing sources for the components you want, or explicitly skip a component. Applying a preset replaces the component layout in the unsaved draft while retaining the current theme, page content and valid navigation sources; **Save page** persists it. Presets do not start collectors or insert example values. [Preset layouts and integration guide](docs/DASHBOARDS.md) · [Versioned data examples](https://github.com/zhigege666/Lingshu-Home/blob/v0.6.0/examples/dashboard-data/README.md).

Two extension types are part of the contract: typed panel renderers and full-page themes. Installing arbitrary third-party theme packages, knowledge-base connectors, and general real-time adapters are future work. The admin and login pages remain host-owned interfaces.

### Icon libraries and website icons

Link and category editors share a searchable icon picker. Home provides 120 bundled Lucide icons in eight groups, with Chinese/English names and aliases such as NAS, Docker and AI. Built-in results include visible labels and 24-item pagination. You can also import a schema-versioned JSON library, or one PNG, JPEG or supported static SVG file. Imported libraries belong to the current space and retain their source/license information. A library still needed by saved content cannot be deleted if doing so would remove that content's last copy of an icon.

**Site settings → Automatically fetch website icons** defaults to on. New Web bookmarks and browser-bookmark imports use automatic mode: the bookmark saves first, then a bounded background queue fetches its website-origin icon. Selecting an image switches that link to manual mode; existing links and offline starter icons are preserved. Turning the switch off stops automatic work and retains saved images. A link's **Fetch website icon** action remains available for an explicit lookup.

Visitors read Home's authorized local images. Browser HTTP caching uses ETag revalidation; loading a homepage never triggers a website lookup or a third-party favicon proxy. The empty queue has no polling timer. Home also fetches icons from reachable LAN services and custom HTTP/HTTPS ports; image import remains available for sites that require sign-in or unsupported image formats. Library imports/deletions and explicit website-cache writes persist immediately, while a link/category's manual selection is saved with its form. [Import instructions and limits](docs/USER_GUIDE.md#choose-or-import-icons) · [Icon storage, API and fetch rules](docs/ICONS.md).

### Network settings and internal/external routes

Admin → Network settings provides default-on browser route selection and a default-direct server outbound proxy. Bookmarks can explicitly declare internal/external alternatives. A click prefers an internal response within a bounded budget and falls back to an external or primary URL when detection is unavailable. Ordinary additional links do not participate, and an idle homepage does not scan the network.

An Owner can configure an HTTP, HTTPS or SOCKS5 proxy with encrypted, write-only credentials. It applies to server icon, template, calendar, weather and external-data fetches; bookmark navigation uses the visitor's own network. Component import can discover and select multiple compatible templates before preview/source binding. [Network configuration, protocol and limits](docs/NETWORK.md).

### External writes and MCP

Since 0.0.9, MCP uses the space bound to the PAT authenticated for each call when the client omits `spaceId`. For example, call `documents_list` with `{}`; read-only filters may omit `input`, while required IDs and mutation inputs remain mandatory. To create a note without a default write directory, call `document_sources_list` with `{}` and choose an authorized destination with `canWrite:true`. Call `space_current` with `{}` when the space name or ID is needed. Document access still requires `documents:read`, and writes also require `documents:write`.

After updating the running Home instance, rediscover its tool schemas in Gate or your MCP gateway, publish the new tools to the intended callers, and refresh the client's definitions. Compare the authenticated Home `tools/list` with that connection's gateway catalog if a tool is missing; see the [upgrade and discovery checks](docs/INTEGRATIONS.md#mcp-transport). Gateway publication does not update the Home service itself.

Use scoped personal access tokens for external clients. `external-push` sources accept complete validated navigation, calendar, weather, metric or status snapshots with a request ID and an expected revision or monotonic sequence. Replaying the same request is idempotent; conflicting or stale updates are rejected. External snapshots do not overwrite the local navigation dataset.

MCP is served at **`/mcp`** using Streamable HTTP and calls the same authorization and business logic as the HTTP API. Tools cover authorized navigation, bookmarks, pages, data sources, and synchronization. See [API reference](docs/API.md) and [integration guide](docs/INTEGRATIONS.md) for scopes, request formats, and client examples.

### GitHub Traffic

The GitHub Traffic source polls on a schedule and supports queued manual refreshes. Its first complete successful capture becomes an immutable repository baseline. Daily UTC observations are retained locally beyond GitHub's rolling window, while missing days remain missing and unique visitor counts retain GitHub's aggregation semantics.

Configure the repository and a suitably scoped GitHub token in the admin interface. SSH access to a Git repository does not grant access to its Traffic REST API. No real repository baseline is bundled with Home. Tokens stay encrypted on the server and are never sent to homepage panels. Cached data remains available when an upstream request fails, with freshness and error status shown separately.

## Verification and maintenance

Run these commands in a source checkout; release-runtime checks are in the user guide.

```bash
python3 scripts/check_repository.py
cd server
go test ./...
```

The HTTP runner exercises fresh disposable instances and a real process restart. It refuses existing initialized databases and non-loopback targets. Go provider suites use nine distinct fresh PostgreSQL databases through `LINGSHU_TEST_POSTGRES_URL`, `LINGSHU_TEST_INTEGRATIONS_POSTGRES_URL`, `LINGSHU_TEST_ICONS_POSTGRES_URL`, `LINGSHU_TEST_COMPONENTS_POSTGRES_URL`, `LINGSHU_TEST_COMPONENT_MIGRATION_POSTGRES_URL`, `LINGSHU_TEST_NAVIGATION_POSTGRES_URL`, `LINGSHU_TEST_DOCUMENT_POSTGRES_URL`, `LINGSHU_TEST_BOOKMARK_CONTEXT_POSTGRES_URL` and `LINGSHU_TEST_STORAGE_POSTGRES_URL`. These include component, navigation, document, bookmark-context and storage/profile groups; document migrations 008/009 have preservation and rollback cases for both providers; language and migration 007 cases use isolated schemas in the icon test database. HTTP acceptance uses its own databases. An unset PostgreSQL variable skips its suite and is not a passing provider check. See [test instructions and coverage](https://github.com/zhigege666/Lingshu-Home/blob/v0.6.0/tests/README.md) and [provider isolation](docs/STORAGE.md#provider-validation).

Every change set maintains the changelog and relevant public documentation. **Every release must update both `README.md` and `README.zh-CN.md` and its dated `CHANGELOG.md` section**, including the current version, download/source links, image pin, visible changes and upgrade guidance. The release gate checks both READMEs and the changelog against the preceding release; GitHub release notes come from the same dated entry. `VERSION` is the only manually maintained product version. Build outputs and release tags derive from it. Release descriptions come from the matching dated changelog entry, and release automation requires the application validation gates before publication. Creating or pushing a tag is a separate release action.

Private design documents and visual explorations are excluded from Git, Docker contexts, frontend resources, and release artifacts. Public API and deployment documentation are maintained in `docs/`.

Tailwind class discovery is explicitly limited to `web/src`. Build-output directories, public assets and private documents do not influence generated styles. Source-file counts, output identity checks and browser timings belong to the specific run recorded in [tests/README.md](https://github.com/zhigege666/Lingshu-Home/blob/v0.6.0/tests/README.md) and [PERFORMANCE.md](docs/PERFORMANCE.md), rather than a standing performance promise.

### Historical verification

The following paragraph records the earlier visual-editor/icon development iteration. See the release-specific verification record for the scope of 0.6.0 checks.

The earlier visual editor passed eight real browser workflows in each interface language, including a deliberate save, full reload and revision-checked restoration. Icon import, persistence, reference protection and invalid-pack rollback passed in both languages; website retrieval and a repeat cache hit were verified against the TypeScript website. GitHub lookup still timed out in the validation environment. SQLite, isolated PostgreSQL databases and the Docker runtime were also checked; see the [verification record](https://github.com/zhigege666/Lingshu-Home/blob/v0.0.1/tests/README.md) for each result's scope. The [performance report](docs/PERFORMANCE.md) compares the development build with its predecessor using twelve fresh desktop browser contexts. Earlier interface checks are retained as historical evidence.

## Documentation

| Resource | Link |
| --- | --- |
| 中文说明 | [README.zh-CN.md](README.zh-CN.md) |
| Everyday operation (English) | [docs/USER_GUIDE.md](docs/USER_GUIDE.md) |
| 日常操作（中文） | [docs/USER_GUIDE.zh-CN.md](docs/USER_GUIDE.zh-CN.md) |
| Performance methodology and results | [docs/PERFORMANCE.md](docs/PERFORMANCE.md) |
| API and page schema | [docs/API.md](docs/API.md) |
| Unraid installation and upgrades | [docs/UNRAID.md](docs/UNRAID.md) · [简体中文](docs/UNRAID.zh-CN.md) |
| Storage, migrations, backup/restore | [docs/STORAGE.md](docs/STORAGE.md) |
| File-backed library and Agent usage context | [docs/DOCUMENT_LIBRARY.md](docs/DOCUMENT_LIBRARY.md) |
| Composable document activity and Agent queries | [docs/DOCUMENT_ACTIVITY.md](docs/DOCUMENT_ACTIVITY.md) |
| HTTPS and storage transport boundaries | [docs/TRANSPORT_SECURITY.md](docs/TRANSPORT_SECURITY.md) |
| Network proxy and internal/external bookmark routing | [docs/NETWORK.md](docs/NETWORK.md) |
| Dashboard presets and data handoff | [docs/DASHBOARDS.md](docs/DASHBOARDS.md) |
| Work board and Agent operations | [docs/WORK_ITEMS.md](docs/WORK_ITEMS.md) |
| Sources, external pushes, MCP, GitHub Traffic | [docs/INTEGRATIONS.md](docs/INTEGRATIONS.md) |
| Components, calendar/weather, template import and data contracts | [docs/COMPONENTS.md](docs/COMPONENTS.md) |
| Icon libraries, formats and website cache | [docs/ICONS.md](docs/ICONS.md) |
| Test instructions | [tests/README.md](https://github.com/zhigege666/Lingshu-Home/blob/v0.6.0/tests/README.md) |
| Changes | [CHANGELOG.md](CHANGELOG.md) |
| Contribution rules | [AGENTS.md](https://github.com/zhigege666/Lingshu-Home/blob/v0.6.0/AGENTS.md) |
| Bundled icon sources | [assets/icons/manifest.json](https://github.com/zhigege666/Lingshu-Home/blob/v0.6.0/assets/icons/manifest.json) |
| Versioning and releases | [docs/RELEASING.md](docs/RELEASING.md) |
| Third-party notices | [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) |

## License

Copyright 2026 zhigege666 and Lingshu-Home contributors.

Original code and documentation are licensed under [Apache License 2.0](LICENSE). Third-party components and assets retain their original licenses. The code license does not grant trademark rights to the project name or brand marks.
