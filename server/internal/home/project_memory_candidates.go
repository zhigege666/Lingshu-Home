package home

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// 提议和人工确认共用正文与可选依据。身份、状态、条目 ID 和审核时间均由服务端提供。
type projectMemoryDraft struct {
	Kind               string `json:"kind"`
	Title              string `json:"title"`
	Content            string `json:"content"`
	Source             string `json:"source"`
	EvidenceDocumentID string `json:"evidenceDocumentId,omitempty"`
	EvidenceRevision   string `json:"evidenceRevision,omitempty"`
	ReviewOn           string `json:"reviewOn,omitempty"`
}

func (d *projectMemoryDraft) fields() map[string]any {
	return map[string]any{"kind": &d.Kind, "title": &d.Title, "content": &d.Content, "source": &d.Source,
		"evidenceDocumentId": &d.EvidenceDocumentID, "evidenceRevision": &d.EvidenceRevision, "reviewOn": &d.ReviewOn}
}

func checkProposalMetadataKeys(remaining map[string]any) error {
	_, missingID := remaining["evidenceDocumentId"]
	_, missingRevision := remaining["evidenceRevision"]
	if missingID != missingRevision {
		return invalid("Supply evidenceDocumentId and evidenceRevision together.")
	}
	return nil
}

func (d projectMemoryDraft) activeEntry(id string) (projectMemoryEntry, error) {
	entry := projectMemoryEntry{ID: id, State: "active", Kind: d.Kind, Title: d.Title, Content: d.Content, Source: d.Source,
		EvidenceDocumentID: d.EvidenceDocumentID, EvidenceRevision: d.EvidenceRevision, ReviewOn: d.ReviewOn}
	if err := validateProjectMemoryMetadata(entry); err != nil {
		return entry, err
	}
	if !entry.valid() {
		return entry, invalid("Provide a valid kind, title, content and source.")
	}
	return entry, checkMemorySensitive(d.Title, d.Content, d.Source)
}

type projectMemoryProposal struct {
	projectMemoryDraft
	ProjectID   string `json:"projectId"`
	ProjectName string `json:"projectName,omitempty"`
	SourceID    string `json:"sourceId"`
	runID       string
}

type projectMemoryCandidate struct {
	projectMemoryProposal
	ID              string `json:"id"`
	SourceName      string `json:"sourceName"`
	EvidenceType    string `json:"evidenceType,omitempty"`
	Status          string `json:"status"`
	Resolution      string `json:"resolution"`
	CreatedAt       string `json:"createdAt"`
	SubmittedBy     string `json:"submittedBy"`
	ReviewedAt      string `json:"reviewedAt,omitempty"`
	DocumentID      string `json:"documentId,omitempty"`
	EntryID         string `json:"entryId,omitempty"`
	reservedEntryID string
	retire          *projectMemoryEntry // 仅本次自动核验生成，不接受调用方指定。
}

// 预留独立 UUID。请求 ID 由调用者指定，不能让它成为原件中可被覆盖的条目 ID。
func newProjectMemoryEntryID() string {
	var id [16]byte
	rand.Read(id[:])
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
}

const memoryCandidateFields = `c.id,c.source_id,c.project_id,c.project_name,c.kind,c.title,c.content,c.source,
	c.evidence_document_id,c.evidence_revision,c.review_on,c.run_id,c.status,c.resolution,c.created_at,c.submitted_by,c.reviewed_at,c.document_id,c.entry_id`
const memoryCandidateColumns = memoryCandidateFields + ",s.name"
const memoryCandidateSources = ` FROM project_memory_candidates c
    JOIN document_sources s ON s.id=c.source_id AND s.space_id=c.space_id`
const memoryCandidateWhere = ` WHERE c.space_id=? AND s.enabled=?`
const memoryCandidateFrom = memoryCandidateSources + memoryCandidateWhere

func scanMemoryCandidate(row interface{ Scan(...any) error }, extra ...any) (*projectMemoryCandidate, error) {
	c := &projectMemoryCandidate{}
	fields := []any{&c.ID, &c.SourceID, &c.ProjectID, &c.ProjectName, &c.Kind, &c.Title, &c.Content, &c.Source,
		&c.EvidenceDocumentID, &c.EvidenceRevision, &c.ReviewOn, &c.runID, &c.Status, &c.Resolution, &c.CreatedAt, &c.SubmittedBy, &c.ReviewedAt, &c.DocumentID, &c.reservedEntryID, &c.SourceName}
	err := row.Scan(append(fields, extra...)...)
	if c.Status == "accepted" {
		c.EntryID = c.reservedEntryID
		if c.verifiedDelivery() {
			c.EvidenceType = "delivery"
		}
	}
	return c, err
}

func (c *projectMemoryCandidate) verifiedDelivery() bool {
	return c.Resolution == "verified_run" && strings.HasPrefix(c.runID, "delivery:")
}

func (c *projectMemoryCandidate) receipt() map[string]any {
	result := map[string]any{"id": c.ID, "status": c.Status, "resolution": c.Resolution}
	if c.Status == "accepted" {
		result["documentId"], result["entryId"] = c.DocumentID, c.EntryID
		if c.verifiedDelivery() {
			result["evidenceType"] = "delivery"
		}
	}
	return result
}

func (a *App) proposeProjectMemory(r *Request) (*Response, error) {
	if !r.Bearer || r.TokenSourceID != "" || !r.AllowedActions["documents:propose"] || !r.AllowedActions["documents:read"] {
		return nil, forbidden()
	}
	var input projectMemoryProposal
	var requestID string
	var name *string
	var run, delivery json.RawMessage
	var check *deliveryCheck
	fields := input.fields()
	fields["runReceipt"] = &run
	fields["delivery"] = &delivery
	fields["projectId"], fields["projectName"], fields["sourceId"], fields["requestId"] = &input.ProjectID, &name, &input.SourceID, &requestID
	if err := decodeMemoryObject(r.Input, fields); err != nil {
		return nil, err
	}
	if !projectMemoryEntryID.MatchString(requestID) {
		return nil, invalid("A lowercase UUID requestId is required.")
	}
	if name != nil {
		if err := checkMemorySensitive(*name); err != nil {
			return nil, err
		}
		if !validProjectMemoryName(*name) {
			return nil, invalid("Provide a projectName of 1–80 characters without surrounding spaces or markup.")
		}
		input.ProjectName = *name
	}
	if delivery != nil {
		if run != nil || name == nil {
			return nil, invalid("A delivery requires a project name and no other evidence.")
		}
		for key := range input.fields() {
			if _, omitted := fields[key]; !omitted {
				return nil, invalid("A delivery cannot supply text, evidence or a review date.")
			}
		}
		var err error
		check, err = input.prepareDelivery(a.config.deliveryFile, delivery)
		if err != nil {
			return nil, err
		}
	} else if run != nil {
		if !r.canAttestProjectMemoryRun() {
			return nil, forbidden()
		}
		// decodeMemoryObject 删除已出现的键；即使空串也是调用方主动提供的正文。
		for key := range input.fields() {
			if _, omitted := fields[key]; !omitted {
				return nil, invalid("A runReceipt cannot supply model text, evidence or a review date.")
			}
		}
		if err := input.applyRunReceipt(run); err != nil {
			return nil, err
		}
	} else if err := checkProposalMetadataKeys(fields); err != nil {
		return nil, err
	}
	if _, omitted := fields["evidenceDocumentId"]; !omitted && input.EvidenceDocumentID == "" {
		return nil, invalid("Omit empty evidence fields when proposing project memory.")
	}
	if _, omitted := fields["reviewOn"]; !omitted && input.ReviewOn == "" {
		return nil, invalid("Omit an empty reviewOn when proposing project memory.")
	}
	entryID := newProjectMemoryEntryID()
	entry, err := input.activeEntry(entryID)
	if err != nil {
		return nil, err
	}
	source, d, err := a.projectMemoryTarget(r, input.SourceID, input.ProjectID, false)
	if err != nil {
		return nil, err
	}
	if err := originalWriteError(source.ReadOnly, source.Status); err != nil {
		return nil, err
	}
	// 只有固定的提议令牌可使用服务端查询权限。先检查它，再允许原请求回读。
	var submitter, tokenID string
	if err := r.Q.QueryRowContext(r.HTTP.Context(), a.store.Query("SELECT id,name FROM integration_tokens WHERE token_hash=? AND user_id=? AND space_id=?"), r.BearerTokenHash, r.User.ID, source.SpaceID).Scan(&tokenID, &submitter); err != nil {
		return nil, err
	}
	if check != nil && check.Settings.ProposerTokenID != tokenID {
		return nil, forbidden()
	}
	// 先检查此次指定的来源。旧来源解绑后仍占用空间内的 requestId，查重不能过滤已解绑记录或返回其名称。
	ctx := r.HTTP.Context()
	query := "SELECT " + memoryCandidateFields + ",'' FROM project_memory_candidates c WHERE c.space_id=? AND c.request_id=?"
	prior, err := scanMemoryCandidate(r.Q.QueryRowContext(ctx, a.store.Query(query), source.SpaceID, requestID))
	if err == nil {
		if prior.projectMemoryProposal != input {
			return nil, conflict("That requestId was already used for a different proposal.")
		}
		return ok(prior.receipt()), nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if check != nil {
		if r.verifiedDelivery == "" {
			return &Response{delivery: check}, nil
		}
		if r.verifiedDelivery != check.Key {
			return nil, deliveryUnconfirmed
		}
	}
	if checkMemorySensitive(submitter) != nil {
		submitter = r.User.Username
		if checkMemorySensitive(submitter) != nil {
			submitter = "MCP"
		}
	}
	// 先持久化原始输入及预留 ID。后续核对、磁盘或索引出现异常时，原请求只回读，不自动重复写。
	c := &projectMemoryCandidate{ID: newID(), projectMemoryProposal: input, SubmittedBy: submitter, Status: "pending",
		Resolution: "verification_failed", reservedEntryID: entryID, CreatedAt: documentActivityStamp(time.Now())}
	_, err = r.Q.ExecContext(ctx, a.store.Query(`INSERT INTO project_memory_candidates
		(id,space_id,source_id,request_id,project_id,project_name,kind,title,content,source,submitted_by,created_at,entry_id,
		 evidence_document_id,evidence_revision,review_on,run_id,submitter_token_id,resolution)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`), c.ID, source.SpaceID, c.SourceID, requestID, c.ProjectID, c.ProjectName,
		c.Kind, c.Title, c.Content, c.Source, c.SubmittedBy, c.CreatedAt, c.reservedEntryID, c.EvidenceDocumentID, c.EvidenceRevision, c.ReviewOn, c.runID, tokenID, c.Resolution)
	if err != nil {
		return nil, err
	}
	return &Response{AfterTransaction: func() (*Response, error) {
		return a.resolveProjectMemoryProposal(r, source, d, c, entry)
	}}, nil
}

func projectMemoryBrowserSpace(r *Request) (*Space, error) {
	if err := r.requireBrowserSession(); err != nil {
		return nil, err
	}
	space, working, err := r.documentSpace(false)
	if err != nil {
		return nil, err
	}
	if !working {
		return nil, forbidden()
	}
	return space, nil
}

func projectMemoryPageQuery(r *Request) (q string, offset, limit int, err error) {
	params, parseErr := url.ParseQuery(r.HTTP.URL.RawQuery)
	bad := invalid("Use one search query, offset 0–1000000 and limit 1–100.")
	if parseErr != nil || len(params["q"]) > 1 || bounded(params.Get("q"), "q", 1024) != nil {
		return "", 0, 0, bad
	}
	number := func(key string, fallback, min, max int) (int, error) {
		values, ok := params[key]
		if !ok {
			return fallback, nil
		}
		n, e := strconv.Atoi(values[0])
		if len(values) != 1 || e != nil || n < min || n > max {
			return 0, bad
		}
		return n, nil
	}
	if offset, err = number("offset", 0, 0, 1000000); err != nil {
		return "", 0, 0, err
	}
	if limit, err = number("limit", 30, 1, 100); err != nil {
		return "", 0, 0, err
	}
	return strings.ToLower(strings.TrimSpace(params.Get("q"))), offset, limit, nil
}

func (a *App) projectMemoryPendingCount(r *Request, spaceID string, scope projectMemoryScopeKey) (int, error) {
	var count int
	from, args := scope.filterCandidates(memoryCandidateFrom+" AND c.status='pending'", []any{spaceID, true})
	err := r.Q.QueryRowContext(r.HTTP.Context(), a.store.Query("SELECT COUNT(*)"+from), args...).Scan(&count)
	return count, err
}

func (c *projectMemoryCandidate) matches(q, currentName string) bool {
	// 来源 ID 是随机十六进制串，仅允许完整匹配，避免短关键词误中整批无关候选。
	if c.SourceID == q || len(q) >= 8 && strings.HasPrefix(c.ID, q) {
		return true
	}
	for _, value := range []string{c.ProjectID, c.ProjectName, currentName, c.Title, c.Content, c.Source, c.SourceName} {
		if strings.Contains(strings.ToLower(value), q) {
			return true
		}
	}
	return false
}

func (a *App) listProjectMemoryCandidates(r *Request) (*Response, error) {
	space, err := projectMemoryBrowserSpace(r)
	if err != nil {
		return nil, err
	}
	q, offset, limit, err := projectMemoryPageQuery(r)
	if err != nil {
		return nil, err
	}
	params := r.HTTP.URL.Query()
	status := "pending"
	if params.Has("status") {
		status = params.Get("status")
		if len(params["status"]) != 1 || (status != "pending" && status != "accepted" && status != "ignored") {
			return nil, invalid("Use pending, accepted or ignored for status.")
		}
	}
	scope, err := projectMemoryScopeQuery(r)
	if err != nil {
		return nil, err
	}
	pending, err := a.projectMemoryPendingCount(r, space.ID, scope)
	if err != nil {
		return nil, err
	}
	ctx := r.HTTP.Context()
	// 唯一的同源路径只对应一份工作文档，直接关联索引标题，不逐条取文档或读取正文。
	from := memoryCandidateSources + ` LEFT JOIN documents d ON d.source_id=c.source_id AND d.space_id=c.space_id
        AND s.status='ready' AND d.status='ready' AND d.relative_path=? || c.project_id || '.md'` + memoryCandidateWhere + " AND c.status=?"
	from, args := scope.filterCandidates(from, []any{projectMemoryPathPrefix, space.ID, true, status})
	if params.Has("resolution") {
		filter := params.Get("resolution")
		if len(params["resolution"]) != 1 {
			return nil, invalid("Supply one resolution filter.")
		}
		switch {
		case status == "accepted" && filter == "automatic":
			from += " AND c.resolution IN ('verified_document','verified_run')"
		case status == "ignored" && filter == "duplicate":
			from += " AND c.resolution='duplicate'"
		case status != "pending" && filter == "manual":
			from += " AND c.resolution='manual'"
		default:
			return nil, invalid("Use automatic or manual for accepted proposals, duplicate or manual for ignored proposals.")
		}
	}
	columns, order := memoryCandidateColumns+",COALESCE(d.title,'')", " ORDER BY c.created_at DESC,c.id DESC"
	total := pending
	var title string
	if q == "" {
		if status != "pending" {
			if err := r.Q.QueryRowContext(ctx, a.store.Query("SELECT COUNT(*)"+from), args...).Scan(&total); err != nil {
				return nil, err
			}
		}
		order += " LIMIT ? OFFSET ?"
		args = append(args, limit, offset)
	} else {
		// SQLite 的 LOWER 只处理 ASCII。搜索时逐行做与记忆中心一致的 Unicode 字面匹配，仅保留本页。
		total = 0
	}
	rows, err := r.Q.QueryContext(ctx, a.store.Query("SELECT "+columns+from+order), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]*projectMemoryCandidate, 0, limit)
	for rows.Next() {
		c, err := scanMemoryCandidate(rows, &title)
		if err != nil {
			return nil, err
		}
		currentName, indexed := indexedProjectMemoryName(c.ProjectID, title)
		if q != "" {
			if !c.matches(q, currentName) {
				continue
			}
			total++
			if total <= offset || len(items) == limit {
				continue
			}
		}
		// 搜索保留提交时的原名，列表优先展示正式名称；详情仍返回原始提议。
		if indexed {
			c.ProjectName = currentName
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var next any
	if offset+len(items) < total {
		next = offset + len(items)
	}
	return ok(map[string]any{"items": items, "total": total, "nextOffset": next, "pendingCount": pending}), nil
}
