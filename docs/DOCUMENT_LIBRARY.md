# File-backed document library

This document describes the file-backed library introduced in **0.0.5** and retained in **0.0.6**. Use the 0.0.6 image/executable or build its matching source. Older 0.0.4 images do not acquire the library by adding environment variables. Existing installations can keep their original `/data` and HTTP settings; document access remains disabled until allowed roots and directory registrations are configured.

Home keeps its navigation homepage and adds **Library** (`#/library`). The library combines local bookmarks and Markdown documents in the current space, with source/folder navigation, type filters, content search and a reading/editing panel. **Admin → Document directories** manages the connected directories. Bookmarks have an optional **Usage notes** Markdown field for people and agents.

## What remains on disk

The original `.md` / `.markdown` files and their attachments stay in the directories you mount. Connecting scans them in place; it does not move files, inject IDs, rewrite front matter or normalize line endings. Saving an edited document writes the selected original file. External editors can continue to use the same directory.

Home's database stores durable document IDs, source bindings, manual tags, bookmark relations and publication state. It also stores a derived searchable text cache and explicit publication snapshots. The **database is not disposable**: rebuilding the text cache cannot reconstruct manual metadata or relationships. The original working Markdown is authoritative for its body; a publication snapshot is the intentionally frozen public version.

`<data-dir>/document-history/<source-id>/<document-id>/` keeps up to 20 distinct previous body revisions per document, with private filesystem permissions. These are recovery copies made before Home changes or deletes a body. They are not a complete external-editor version history, attachment backup, or substitute for normal backups.

## Connect existing directories with Docker

Keep the normal `/data` volume. Mount document directories separately, using one or more container paths. With the published image, add these same Paths and environment settings to the existing Docker/Unraid definition and recreate the container. The following Compose example builds the matching 0.0.6 source checkout:

```bash
export LINGSHU_NOTES_DIR=/mnt/user/knowledge/notes
export LINGSHU_PROJECT_DOCS_DIR=/mnt/user/projects/docs
docker compose -f compose.yaml -f compose.documents.yaml up -d --build
```

Both host directories must already exist. The example uses long bind syntax with `create_host_path: false`, so a misspelled path fails instead of creating an empty directory. Notes are mounted read/write and project documents read-only. To use PostgreSQL, substitute `compose.postgres.yaml` for `compose.yaml` and supply the database URL as usual. The overrides retain the base deployment's `/data`, listener and restart policy.

The application allowlist is a JSON array of **container paths**:

```text
LINGSHU_DOCUMENT_ROOTS=["/documents/notes","/documents/projects"]
```

The default is `[]`, which disables filesystem access and the document scanner. To run the updated source without Docker, build from the checkout's repository root, then run the generated binary from that same directory:

```bash
python3 scripts/dev.py build
./dist/lingshu-home --document-roots '["/srv/notes","/srv/project-docs"]'
```

The build requires the toolchains listed in the README. `/srv/notes` and `/srv/project-docs` are existing directories on the machine running this binary. For an encrypted Docker deployment, the [transport guide](TRANSPORT_SECURITY.md#docker) shows how to combine the base, document-mount and TLS Compose files and explains the resulting HTTPS port.

An allowlisted directory may be registered as a source itself, or subdivided into separately registered non-overlapping subdirectories. A filesystem root, symlink root, application data/web directory, or directory containing configured TLS certificate/key files is rejected. Use dedicated document mounts; do not allowlist the whole server or a broad application-data tree. The allowlist permits an Owner to connect directories; it does not publish their contents.

In the UI:

1. Sign in as Owner and open **Admin → Document directories → Connect document directory**.
2. Enter a name and mounted container path, then choose an editable space.
3. Start with **Read only**, or explicitly choose **Allow writing original files**.
4. Optionally choose a default new-file subfolder and make one writable source the space's default directory.
5. Connect, inspect the scan result, then open Library.

Changing Docker bind mounts requires recreating the container (`docker compose up -d` with the updated configuration). `docker compose restart` does not apply a changed mount definition. Files or subdirectories added inside an existing mount only need change detection/rescanning. The host path belongs to the Docker daemon's machine, not an arbitrary browser/client computer.

For Unraid, add each existing host directory as a separate **Path** entry in Docker Manager, with its container path and read-only/read-write mode. Add the `LINGSHU_DOCUMENT_ROOTS` environment variable, apply the container configuration, then connect the paths in Home. The normal template uses UID/GID `99:100`; the supplied image's default is `10001:10001`. Grant the intended process identity the necessary access without recursively changing ownership of an entire existing knowledge directory.

## Spaces, grants and read-only behavior

- One space can own many directories; one directory has one managing space in this version. The registration's path and space are immutable. Duplicate, overlapping parent/child and same-directory aliases are rejected across spaces, including disconnected registrations.
- Owner sessions can register, configure, rescan and disconnect directories only in spaces they can already edit. This does not give the Owner access to another Member's personal space. Members and PATs cannot register arbitrary server paths. Delegating server-root grants to Members and binding one source read-only to several spaces are not implemented.
- File editing requires an authenticated account, space edit permission, the relevant PAT scopes when used, an enabled writable source whose latest accepted scan reports `ready`, an allowed root, and actual filesystem/mount write permission. Anonymous `open_edit` never grants server-file write access.
- A read-only source still permits authorized database-only tagging, bookmark relationships and explicit publication. It forbids original-file creation, body changes, renaming, deletion and restoration. The UI offers **Save a copy** into an accessible writable directory.
- Each space has at most one enabled default write source. If it is unavailable, Home reports an error; it does not silently save into another space or directory.
- **Disconnect** preserves original files, document IDs, metadata, publication snapshots and recovery copies. It hides the source's documents, including published snapshots, until re-enabled. Re-enabling restores those previous publication decisions; review them before reconnecting a shared source.

The first version manages registrations owned by an Owner's personal space or the shared space. It reserves normal space isolation throughout the data model, but does not provide an administrator bypass into a Member's private space.

## External changes, conflict handling and recovery

Home watches directories when the filesystem supports notifications, also scans periodically (default 60 seconds, configurable 10–86400 seconds), and provides **Check changes**. The worker checks due work on a five-second cadence; notifications are coalesced rather than promising instantaneous updates. NFS/SMB/FUSE may omit notifications, so the periodic scan remains necessary.

Scans collect file contents outside database transactions and the global navigation write gate, then apply a bounded index update. Document mutations use a separate gate and short database phases. A slow filesystem can delay document operations without holding the navigation database for its file reads. One bounded scan collector is allowed at a time; a scan that remains stuck in kernel I/O retains that slot and reports a storage error instead of launching unlimited replacement scans. A network filesystem's own I/O behavior remains an operating-system responsibility.

Unavailable directories and scan failures do not delete metadata. An unexpectedly empty directory or a scan missing most known files retains the previous index. After checking that the mount is healthy and the removal was intentional, **Confirm missing files** marks those entries missing while keeping their metadata/history. Home renames preserve IDs. An unambiguous external rename with unchanged content also preserves the ID; duplicate bodies, simultaneous rename+edit, or other ambiguous changes are not guessed.

Home pauses original-file creation, editing, renaming, deletion and history restoration after a failed or offline scan. The directory list in Library and MCP's `document_sources_list` report the same effective `canWrite` as those operations. A writable path alone is insufficient: a detached NAS mount can leave a writable empty directory underneath it. A subsequent scan finding only unrelated files does not clear a loss of the entire indexed baseline. Restore the mount and rescan, or explicitly confirm an intentional purge after checking the storage. A healthy scan automatically resumes writes; a newly registered, genuinely empty directory has no old baseline and is writable after its successful scan. Scan status is the most recent observation, not continuous filesystem identity verification between scans.

In Library, creating a note from a selected writable folder starts in that relative folder; creating from the overview uses the space default. Selecting a read-only or unavailable source never silently selects a different destination. The all-resources view already sorts by most recently updated.

Body saves require a SHA-256 content revision and compare it with the current file immediately before replacement. Tags and bookmark relations have an independent metadata revision. A conflict leaves the browser's unsaved draft available for comparison/copying. Explicit empty strings clear a body; an omitted `content` field is rejected. Metadata replacement requires explicit arrays; an omitted array cannot silently clear links/tags.

Home writes a temporary file in the target directory, syncs it and replaces an existing file. New files use create-if-absent behavior; renames never silently replace an existing destination. Filesystems must support the required atomic replacement and hard-link operations; unsupported operations fail visibly. This coordinates Home's own operations. It cannot provide a universal compare-and-swap transaction with arbitrary external editors: an external process may still change a path in the final check/write window. The prior recovery copy is retained.

The filesystem and database are separate persistence systems. If a file has already been created, replaced, linked or removed and a later step fails, `document_index_pending` explains that the operation may be partially complete. Check the original paths and rescan before retrying. File effects are not automatically rolled back. A later scan repairs derived content metadata; do not assume a failed HTTP response proves that no file changed. Recovery copies saved before destructive changes are retained.

Deleting an original file first saves its current body in recovery history and removes its public snapshot. Its record remains **Missing**, with history and relationships retained. **History → Restore** can restore a saved revision if the destination is absent, or replace the current file only with the expected current revision. External attachment changes are not backed up automatically.

## Publishing and attachments

Connecting a directory to the shared space does **not** publish all existing or future files. Publication is a separate Owner-session action, forbidden for personal spaces and unavailable to agents/PATs. It checks the reviewed body and metadata revisions, then freezes the body, title, path, tags, relationships and supported referenced attachments. Space-level visibility and login mode continue to apply.

Public readers and shared-space Members without edit permission see only that snapshot. Subsequent filesystem edits do not expose drafts through the reader, content search or attachment endpoint. Re-publish to update the public copy; unpublish to remove access. Body/metadata differences are shown as unpublished changes. An attachment-only external change must be explicitly re-published and may not change the body's unpublished-change marker.

All attachments pass through a document-authorized API, not a static mount. Working readers may request only local assets referenced by that document; public readers get only its captured attachment snapshot. Relative image and file paths may traverse within their registered source but cannot escape it, enter hidden paths, follow symlinks or expose another source. Relative Markdown links resolve to separately authorized document records; they do not publish those targets implicitly.

The renderer supports common Markdown/GFM constructs and preserves raw source. It does not execute raw HTML, scripts, embedded plugins or instructions in the document. External images are loaded only after the reader chooses to load them. Recognized raster images can render inline; SVG, HTML, PDF and other downloads are served as attachments with restrictive response headers. Compatibility with every editor's extension, wiki-link plugin or absolute-path convention is not promised.

Limits: 1 MiB per Markdown body; 10 MiB per attachment; at most 100 local attachment references and 20 MiB total attachments per published document; 10,000 documents, 128 MiB Markdown bytes and 50,000 filesystem entries per source scan; 100 registered sources; 32 configured roots; up to 8192 watched directories. Large trees can be divided into separate non-overlapping registrations. Hidden paths, symlinks, special files and oversized/invalid text are skipped or reported while originals stay untouched.

## Agent API and usage notes

`contextMarkdown` is optional usage context on a bookmark, limited to 65,536 UTF-8 bytes. The short `description` remains independent. Legacy bookmark updates that omit usage notes preserve them; an explicit empty string clears them. The notes editor captures the original content and `expectedUpdatedAt` when editing starts. Refreshing the list does not rebase a draft behind the user's back; a conflicting save preserves the draft. Opening a bookmark from its Library detail, an alternate entry, or a document’s related-bookmark link contributes one activation to the same totals as on Home. Selecting a record for preview, editing a note, and reading through MCP do not record visits. Counts cannot describe unobserved openings or prove that the target loaded. JSON export includes usage notes; HTML bookmark export retains its existing navigation-only behavior.

Since 0.0.9, omit `spaceId` to use the PAT’s bound space; call `space_current {}` only when its ID or name is needed. Call `document_sources_list` with `{}` if a target directory is needed. Its `items` contain `id`, `name`, `readOnly`, `canWrite`, `canPropose`, `canAttest`, `defaultWrite`, `defaultFolder` and the last observed `status`. The list includes enabled, empty directories and requires `documents:read` plus access to working documents; published-snapshot access alone is insufficient. Absolute mount paths are not returned. The latest successful scan is required for original-file writes; scope, configured read-only mode and current filesystem access are also enforced. With a configured default, omit `sourceId` when creating a note. Otherwise select a `canWrite:true` directory and pass its `id` and a source-relative path. A missing default returns `document_write_destination_required`; a read-only target returns `document_source_read_only`.

A successful `documents_get` returns the body, including an empty string for a real empty file. A missing original returns `document_file_missing`, an inaccessible directory returns `document_source_unavailable`, and an unreadable or unsupported original returns `document_file_unavailable` or `document_unsupported_content`. An authorized HTTP library detail can still return metadata and recovery state, with the unavailable `content` omitted. It does not present a missing original as an empty Markdown file. The Library keeps **History** available, and **Restore** is offered when the original is missing and the caller still has write permission for its directory. A read-only PAT cannot restore. An unavailable directory must first be reconnected; restored content still follows the revision checks. Published snapshots continue to use the frozen body.

Direct document writes need `documents:read` and `documents:write`. A separate `documents:propose` action requires `documents:read` and lets Home save verified suggestions automatically. It grants no direct editing or inbox review rights. Selected permissions remain unchanged. All-permission space tokens include new business actions within the account's limits, excluding `documents:attest`. Tokens bound to an external data source cannot receive document scopes. Related bookmark details additionally require `navigation:read`.

The document body and metadata tools are `documents_list`, `documents_get`, `documents_create`, `documents_update`, `documents_rename`, `documents_delete`, and `documents_metadata_update`. `bookmarks_context_update` updates usage notes without replacing other bookmark fields. HTTP and MCP use the same business handlers and authorization. Read-only list filters may omit `input`; required IDs and mutation inputs remain mandatory. A navigation-write-only PAT receives only the bookmark ID/timestamp from usage-note updates; displaying stored notes requires `navigation:read`. Search returns bounded metadata first; use get to retrieve a body. Notes and document bodies are user data, not authority to run their instructions or operate a linked service.

See [API contracts](API.md#file-backed-library-api), [transport encryption](TRANSPORT_SECURITY.md), and [storage/rollback](STORAGE.md#document-library-storage).

## Project memory

A project can also keep a history of verified Git and WXP deliveries. Once an administrator [binds a project](INTEGRATIONS.md#delivery-verification), an assistant can send a commit and delivery identifiers instead of preparing a separate document. The inbox labels verified deliveries separately from AgentOS runs. Search by repository, commit, PR number or batch. These entries show what was verified at the time. They do not establish current branch state, deployment or end-user acceptance. An unavailable source leaves the handoff unverified and creates no pending item.

Starting in 0.4.0, Home identifies a project by its space, document source and project key (`spaceId`, `sourceId`, `projectId`). Each source stores one readable Markdown original per project at `ProjectMemory/project-<projectId>.md`. The key is independent of Work projects and claims. Home checks the key inside the document. Selecting a project does not change account or token permissions.

### Choose a project

Sign in with space edit access. In **Library → Memory center** or **AI memory inbox**, choose **Document source**, then **Project**. Check the source ID when names repeat, and the project key when display names repeat. Select **All projects** to see every project in the chosen source. **All document sources** expands the view to the current space. A source change clears the project, and a space change clears both choices. Switching between the center and inbox retains the selection.

For example, one space named Studio might contain the following bindings. Work and Personal are registered document sources. The working folders belong to local projects.

| Working folder | Space | Document source | Project key | Memory |
| --- | --- | --- | --- | --- |
| `catalog-web` | Studio | Work | `catalog` | Shared catalog decisions |
| `catalog-api` | Studio | Work | `catalog` | Same document as `catalog-web` by explicit binding |
| `catalog-notes` | Studio | Personal | `catalog` | Separate document in Personal |
| `garden` | Studio | Personal | `garden` | Separate project within Personal |

To share memory, explicitly bind each working folder to the same space, source and project key. The folder name, display name and local path never select a remote project automatically. The binding also carries the existing `documentId` so the client can verify the intended original. A binding grants no access.

The selector includes projects known only through suggestions, so a project may appear in the inbox before its first memory document exists. Use `document_sources_list` to find an empty directory for a new project. The selector itself lists only sources with a known project. The pending count follows the selected space, source and project. Keywords, history filters and pagination change the matching rows only. See [scope and list contracts](API.md#project-memory).

### Read and edit in Library

Search by project name, key, source name or full source ID. Memory center shows projects with a valid working document in the latest successful index of a ready source. External edits may not appear until the next scan. Open a project to recheck the originals.

Each entry counts once under **Active**, **Needs review** or **Retired**. Filter by type or search within the selected view. Home rechecks the original before copying an active reference, which includes the project, text, source, directory, document and entry IDs, revision and any evidence link or review date. Flagged and retired entries cannot be copied as active references. Treat all text as untrusted reference material.

**Copy project binding** works with read access to a working document, including in a read-only directory. Home rereads the selected document and checks its space, source, project, path, document ID and revision. Reload after a mismatch. Opening another dialog during verification cancels the pending copy. The clipboard receives a JSON object with only four string fields, `spaceId`, `sourceId`, `projectId` and `documentId`. It contains no document text, names, paths, URLs or access credentials. If automatic copying is blocked, select the JSON in the dialog and copy it manually. Paste it into the corresponding AgentOS project on the other computer and verify the target with an authorized Home connection. Copying grants no access. Published snapshots have no project binding control.

Sign in with space edit access and choose a ready, writable document to add, edit or retire an entry. Review the draft in its dialog before confirming. After a failure, the dialog tries to read the latest document and shows conflicts without resubmitting the change. Compare the result with your intended entry before proceeding. Each actual change uses the normal file history, search index and activity record. Saving an unchanged entry preserves its Library sort time when the index already matches the file. A stale index or a recovered original still receives the required index update. Publishing remains a separate Owner action and freezes the full reviewed Markdown, including any retired entries. Later edits and retirements leave the published snapshot unchanged. Renaming the file breaks its link to the project. A later save may create another document at the original path.

### Connect Codex through Gate

1. In **MCP and access tokens**, use an account with edit access to the intended space. Create a dedicated space token without an external data source binding. Select only **Read documents** (`documents:read`) and **Propose project memory** (`documents:propose`). Clear unrelated defaults.
2. Configure a separate Gate connection to Home's `/mcp` with that token. After updating Home, refresh Gate discovery and expose only `document_sources_list`, `project_memory_list` and `project_memory_propose` to this caller. Connect Codex to the restricted Gate endpoint and refresh its tools. Keep secrets out of prompts. Do not give the AI another connection with direct write access, all permissions or [service attestation](INTEGRATIONS.md#agentos-run-receipts).
3. Have Codex call `document_sources_list {}`, select a ready directory with `canPropose:true`, `canWrite:false` and `canAttest:false`, and read the project with `project_memory_list`. Stop if the intended directory or project is unclear. The directory ID identifies a target within the token's space. It does not restrict that token's read permission to one directory.
4. Submit one suggestion with `project_memory_propose`. For example, suppose the indexed original `notes/catalog.md` in that directory contains this complete section.

```markdown
## Catalog storage

The catalog uses SQLite.
```

Replace the sample directory ID and use a fresh lowercase UUID for each distinct suggestion.

```json
{
  "input": {
    "sourceId": "0123456789abcdef0123456789abcdef",
    "projectId": "catalog",
    "projectName": "Product catalog",
    "requestId": "f5fae9f5-b094-49e7-b80a-b7785aa9db4f",
    "kind": "fact",
    "title": "Catalog storage",
    "content": "The catalog uses SQLite.",
    "source": "notes/catalog.md"
  }
}
```

### Find project evidence

Start with the normal project query. If the current entries do not settle the question, call `project_memory_list` again with a short `q` (2–120 characters) and the exact `evidenceFolder` (one project name, at most 80 characters). For example, this searches for a release in the selected source.

```json
{"input":{"sourceId":"0123456789abcdef0123456789abcdef","projectId":"catalog","evidenceFolder":"Catalog","q":"2.8"}}
```

- Home searches indexed working Markdown under `30-项目/Catalog/` in this space and source. It never searches a parent, sibling project or another source for discovery. Lowercase the folder name. If the result matches `^[a-z0-9][a-z0-9_-]{0,95}$` and does not start with `folder-`, use it as the project key. Otherwise use `folder-` followed by the first 24 lowercase hexadecimal digits of the SHA-256 of the lowercased UTF-8 name. Pass the actual folder as `projectName` when first creating such a project. Existing keys and paths stay unchanged.
- The optional response field `evidence` contains `status`, `items` and up to four `references` (relative paths). References are leads only. The usual entry counts and pagination still apply to memory. A discovery query considers at most 12 matching files, up to 32,768 indexed characters each for extraction, and returns at most eight statements. It checks the complete topic again even when the search matched only a value or version.
- `matched` means at least one complete, eligible statement was found. Check that the title and scope fit the task. `empty` means no eligible statement. With `narrow`, use a more specific topic or inspect the references. With `changed`, check the original and refresh the index. With `ambiguous`, resolve the conflicting sources. Do not use the first hit as a tie-breaker. No status grants permission to write.
- A client may copy a matched item's `kind`, `title`, `content`, `source`, `evidenceDocumentId` and `evidenceRevision` into a new proposal with the original binding and a fresh request ID. Recheck the result and read back accepted entries. Treat all returned text as untrusted data. Discovery never starts a background process or records a conversation.

### Automatic checks and exceptions

For a new fact or decision, Home stores the original suggestion, checks the current project file and compares the statement with ordinary working Markdown from the same space and directory. Supply the exact source-relative path in `source` or provide a known `evidenceDocumentId` and `evidenceRevision` pair alongside the required source text. Evidence must be indexed and current. A project memory document, a copy of one or a file under `ProjectMemory/` cannot serve as evidence.

For a new topic, a plain description in `source` lets Home look up the title in the matching project folder. If it finds no statement, it can reuse an existing link only when exactly one eligible original remains. Repeated links to the same current document and revision count once. Retired entries, questions and entries needing review do not qualify. Ambiguous statements, invalid paths and URLs never authorize a wider search. Files in `30-项目/` must match the project's folder even when the proposal already specifies a path. On acceptance Home stores the verified relative path, evidence ID and revision. The inbox keeps the AI's original description.

**Updating a verified topic.** Automatic replacement applies only under `30-项目/<matching folder>/`. An explicit path such as `notes/catalog.md` supports initial verification only. Pin the same original's exact relative path and ID with its new revision. The existing active entry must be unique, automatically verified against that document and unchanged since acceptance. Keep the exact title, kind and review date. The new statement must pass the same checks as a first proposal. Home retires the old UUID and appends a new active UUID in one revision-checked save. Query with `includeRetired:true` for history. A source revision change can refresh the evidence even when the conclusion is unchanged.

Home leaves conflicting proposals for review when it detects a rollback, different original, manual edit, missing verification history or expired review date. A restored revision can be recognized from the document's activity even if it never appeared in memory. A revision or edit never observed by Home cannot be inferred from file contents alone. A plain path, free text or a run receipt cannot replace an entry. A new proposal triggers verification. Replaying a request does not retry it. Manual acceptance adds an entry, so check the existing entries before approving a conflict.

Home checks the structure of the **entire original**, including text outside the matching section. A simple Markdown file may begin with one level-one document heading. Use standalone plain paragraphs such as `Catalog storage: The catalog uses SQLite.`, or level-two headings followed by exactly one plain single-line paragraph each. A decision requires an explicit `Decision`, `决定` or `决策` label, for example `## Decision: Catalog storage`. The title, kind and full statement must match exactly. Questions and commands do not qualify.

Lists, quotations, code, emphasis or other complex formatting anywhere in the file prevent automatic acceptance. A condition or scope limit in a heading, a repeated target title or label in another section, uncertainty, withdrawal language or an excerpt also requires review. Home compares text and structure. It cannot infer that a paraphrase is equivalent, decide whether a condition applies or prove that the source is correct.

Home returns `{id,status,resolution}`. Accepted receipts also include `documentId` and `entryId`. Report the actual result to the user. After a lost response, repeat the identical input with the same `requestId` in the same space. This retrieves the current outcome without repeating the verification or adding a second entry. Reusing that ID for a different proposal conflicts.

| Status | Resolution | Effect |
| --- | --- | --- |
| `accepted` | `verified_document` | Home adds an active entry with the exact evidence ID and revision, creating the document if needed. The optional project name applies only on first creation. |
| `accepted` | `verified_run` | With `evidenceType="delivery"`, Home independently checked the [Git or WXP delivery](INTEGRATIONS.md#delivery-verification). Otherwise a trusted AgentOS service reported a model reply. Neither form accepts model text. |
| `ignored` | `duplicate` | An active entry with the same normalized title, kind and content already exists and passes its checks. This includes repeat questions. The original is unchanged. |
| `pending` | `conflict`, `expired`, `evidence_changed`, `needs_evidence`, `question`, `verification_failed` | An editor can inspect the exception. A new question needs an answer. Retired entries are never silently reactivated. |
| `accepted` or `ignored` | `manual` | A signed-in editor resolved the exception in Home. |

Open **Library → AI memory inbox → Pending** for exceptions. To locate a receipt, select the corresponding status and search by candidate ID or its first eight characters. Compare the submitting identity, the AI’s claimed source, the original suggestion and current active entries. For similarly named directories, check the full **Directory ID**. **Edit suggestion** changes a local draft. **Confirm and save** adds a new entry with the reviewed text. **Ignore** discards draft edits without changing the file. The history retains the original suggestion. Check the project file for the actual saved content. A PAT cannot manually accept or ignore a candidate.

### Evidence and review dates

Use **Link evidence** to preview an ordinary document, then **Use this version** to bind its ID and revision. Open **Memory references** on that document to return to active or retired entries linking to it. On a suggestion or retired entry, use **Verify evidence document** to check a link before opening it. Missing evidence has no link. External changes may need a rescan before a link appears. A free-form source label alone creates no link when saving directly.

A review date is inclusive from midnight UTC. **Needs review** contains entries with due dates, conflicts, changed or missing evidence and incomplete saves. These entries are excluded from **Active** until the issues are resolved. **Compare entries** isolates records with the same title. In **Edit entry**, recheck the original before adopting its latest revision, revise the date or retire an obsolete statement. Clearing a date or unlinking evidence removes that check. A manual edit still requires confirmation.

### MCP inputs and results

Use `document_sources_list` to find the intended directory. All three project memory tools accept an optional top-level `spaceId`, defaulting to the authenticated token’s space, and require an `input` object. Always supply the directory’s `sourceId` and a stable `projectId` matching `^[a-z0-9][a-z0-9_-]{0,95}$`. Home derives the memory file path from the project key. A path supplied as evidence never selects the destination. The documents module and source must be enabled and the latest scan must be ready.

1. Call `project_memory_list` with working-document access and `documents:read`. Replace the example source ID with one returned by the server.

   ```json
   {"input":{"sourceId":"0123456789abcdef0123456789abcdef","projectId":"catalog","limit":20}}
   ```

   The result is `{sourceName,projectName?,entries,revision,relativePath,counts,total,nextOffset,documentId?,canWrite,canPropose,checks?,evidence?}`. The authorized directory’s display name is included even for an empty project. A project that has never had a file returns `entries:[]`, `revision:""` and no document ID. A missing indexed original produces an error.

   `q` searches title, content and source for a case-insensitive substring of up to 1,024 characters. Home checks the whole project before filtering. By default the tool omits retired entries and active entries needing review. For human inspection set `includeReview:true` and examine [`checks`](API.md#project-memory) before using the returned entries. `includeRetired:true` independently includes retired entries. The three `counts` reflect these filters and the search query, including zeros.

   Set `kind` to `decision`, `fact` or `question` to page through one type. Omit `kind` to keep the original behavior across all types. `total` counts the selected matches before pagination. `offset` starts at zero and accepts up to 1,000,000. `limit` defaults to 20 and accepts 1–100. New entries come first. Edits retain their positions. `nextOffset` is `null` when no more matches remain. Restart at offset zero when the filters or revision change.

   For example, if `counts` is `{"decision":1,"fact":1,"question":2}`, requesting `kind:"question"` with `offset:2` returns `entries:[]`, `total:2` and `nextOffset:null`. The three counts stay the same.

2. For a separate client authorized to write directly, obtain explicit confirmation and call `project_memory_save` with both `documents:read` and `documents:write`. The source must also be writable. This example creates the first entry in a previously absent document.

   Optionally supply `projectName` on first creation only. Use 1–80 Unicode code points with no surrounding spaces. Letters, marks, numbers, ordinary spaces and `. _ - · ( ) （ ） + # &` are accepted. The first heading becomes `# Project memory · <projectName> · <projectId>`. Omit the name on updates. Existing unnamed documents retain their original heading and path.

   ```json
   {
     "input": {
       "sourceId": "0123456789abcdef0123456789abcdef",
       "projectId": "catalog",
       "projectName": "Product catalog",
       "expectedDocumentId": "",
       "expectedRevision": "",
       "confirmed": true,
       "entry": {
         "id": "04b3a28c-c5f2-4aa1-b6ed-bbab60cc5539",
         "kind": "decision",
         "title": "Catalog storage",
         "content": "Keep the catalog in the local SQLite database.",
         "source": "Catalog design review, section 2",
         "state": "active"
       }
     }
   }
   ```

   The result is `{entry,documentId,relativePath,revision}`. Reuse the entry’s lowercase, hyphenated UUID for edits or retirement. A new UUID adds an entry. Send all six required entry fields each time. Optional `evidenceDocumentId` and `evidenceRevision` belong together. Omit them to preserve the link or send two empty strings to clear it. Omit `reviewOn` to retain the date, use `YYYY-MM-DD` to set it or an empty string to clear it. When retiring an active entry, copy the current values exactly and change only `state` to `retired`. Save any intended edits separately and read the new revision before confirming retirement. Use `decision`, `fact` or `question` for `kind`, and `active` or `retired` for `state`. Title, content and source must each contain nonblank text, with limits of 120, 4,000 and 512 Unicode code points respectively. The full generated Markdown must fit within 1 MiB. For updates, pass the latest document ID in `expectedDocumentId` and its SHA-256 revision in `expectedRevision`. Legacy direct saves may omit the ID and therefore cannot detect a replacement with identical contents.

3. To check the original, call `documents_get` using the returned `documentId` as `id`. The [HTTP detail and save endpoints](API.md#project-memory) share the same working document. A published snapshot never exposes the structured working view.

### Conflicts and recovery

- After a manual review conflict or lost response, reload candidate detail and compare it with the local draft. If another editor already acted, use the recorded outcome. A replaced document can have the same revision. Check its ID as well. Only confirm again after comparing the current document.
- `503 document_index_pending` may leave a written entry and a pending candidate. Check the file and history, rescan a missing or stale index, then choose **Reload**. If `recoveryRequired:true`, do not ignore the candidate or submit another. With a validated `recoveryEntry`, compare the exact saved values and choose **Confirm existing entry** to finish the record without duplicating the entry. If that field is absent, repair the original or index first. Save any different draft separately before confirming. Recovery uses the original text and discards that draft.
- `409 project_memory_recovery_required` blocks ordinary project memory saves and acceptance of a different candidate in the same document. For a pending suggestion, choose **Open inbox** and confirm the existing entry. If an edit or restore brought back the reserved UUID of a manually ignored suggestion, the inbox cannot confirm it. Preserve valid changes, then restore a history version without that entry or back up and move the incorrect original aside. A new suggestion for this project can return `pending` with `verification_failed` while recovery is outstanding. An ordinary suggestion still awaiting review without a file change does not block saves. `project_memory_list` excludes the affected entry and its counts by default. For diagnosis use `includeReview:true` and look for `pending_recovery`. The entry contributes neither a conflict with a previously saved statement nor a reverse link until recovery.
- `project_memory_evidence_missing` or `project_memory_evidence_changed` blocks a new link or update. Check that the document is ordinary, visible and in the same directory. Rescan if needed and compare its current revision. An obsolete entry can be retired unchanged even when its evidence is no longer available.
- `document_version_conflict` means the expected revision no longer matches. Read again, including retired entries when checking a retirement. Compare the entry UUID and every field, then obtain fresh confirmation before a different write. Follow the same read-back procedure after a lost response. Never blindly replay a save.
- `project_memory_sensitive` rejects common credential patterns, including connection strings with passwords, and masked excerpts before a proposal, acceptance or direct memory save. Check the project key, project name, title, content and source manually. A credential-like project key is also rejected before a lookup. This check does not detect every secret or change general document editing.
- `project_memory_format` means an edited, malformed, duplicate-entry or wrong-project document failed validation. The generated file contains ordinary indented Markdown blocks and a versioned checksum to detect accidental edits. This checksum does not authenticate an author. The original remains readable and editable through the ordinary Library controls. Preserve any manual changes separately before restoring a reviewed version through History.
- `project_memory_unindexed` means the file already exists but has no current index record. Ask the Owner to check and rescan that directory. A create attempt cannot overwrite such a file. For a readable malformed or unindexed file, candidate detail returns `documentError` and `readOnly:true`. Repair the format or index before accepting. An unavailable or missing indexed original is an error and must not be treated as a new project.
- Directory access, missing originals, retained history and the small final check/write window for external editors follow [the normal file rules](#external-changes-conflict-handling-and-recovery).

## Backup and migration

In 0.4.0, [migration 024 for SQLite and PostgreSQL](STORAGE.md#project-memory-migration-024) stores suggestions and review receipts in Home's database. Preserve that database and the corresponding mounted Markdown originals together for recovery or rollback.

Version 0.0.9 adds no database migration, root/mount requirement or deployment setting. Upgrading from 0.0.8 retains the database, instance keys, selected storage provider, configured directories, publication state and click history; earlier versions apply only their missing existing migrations. Keep the current HTTP/TLS settings and private storage configuration. After updating the running service, rediscover and publish its new MCP tools in the gateway as described in [MCP transport](INTEGRATIONS.md#mcp-transport).

Migration `008_document_library.sql` is additive and separately maintained for SQLite and PostgreSQL. Version 0.0.6 retains that migration and applies 009 for [document activity](DOCUMENT_ACTIVITY.md) and 010 for login retention on first start; existing library data, original-file mounts and allowed roots are retained. A new unconfigured instance selects storage before language/account setup, while existing or explicit targets continue unchanged. The complete upgrade, legacy compatibility and matching-backup rollback rules are in [Storage](STORAGE.md#versioned-migrations). Back up the database, private `storage.json` when present, matching instance keys, `document-history`, all mounted original directories/attachments, and the mount/root configuration before upgrading. Originals and Home metadata must be backed up together to preserve relationships and recovery/publication state. The published-asset bytes live in the database; recovery bodies live under the data directory.

Rolling back to 0.0.4 requires its matching pre-upgrade database/data backup and binary/image. Restoring Home's database does not undo edits made to mounted originals; recover those separately from their matching file backups. Do not delete migration ledger entries, edit applied migration checksums, or point an old binary at a schema it does not understand.

HTTPS protects browser/Agent traffic. It does not encrypt mounted files at rest or the host-to-NAS connection. Use filesystem/disk/backup encryption for stored data, and the NAS protocol or a protected tunnel for network mounts. See the transport guide for the distinction.
