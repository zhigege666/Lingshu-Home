package home

import (
	"context"
	"slices"
	"strings"
	"time"
)

type projectMemoryCheck struct {
	Issues        []string `json:"issues"`
	DocumentTitle string   `json:"documentTitle,omitempty"`
}

func normalizedProjectMemoryText(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(value), " "))
}

func validProjectMemoryReviewOn(value string) bool {
	if value == "" {
		return true
	}
	date, err := time.Parse(time.DateOnly, value)
	return err == nil && date.Year() > 0 && date.Format(time.DateOnly) == value
}

func validateProjectMemoryMetadata(entry projectMemoryEntry) error {
	if entry.EvidenceDocumentID != "" || entry.EvidenceRevision != "" {
		if !validID(entry.EvidenceDocumentID) || !validDocumentRevision(entry.EvidenceRevision) || strings.ToLower(entry.EvidenceRevision) != entry.EvidenceRevision {
			return invalid("Supply a lowercase evidenceDocumentId and evidenceRevision together, or clear both.")
		}
	}
	if !validProjectMemoryReviewOn(entry.ReviewOn) {
		return invalid("Use YYYY-MM-DD for reviewOn, or an empty string to clear it.")
	}
	return nil
}

// 旧客户端不知道这三个字段。省略时沿用原条目，只有明确传空串才能解除关联或清除日期。
type projectMemoryMetadataPatch struct {
	EvidenceDocumentID *string
	EvidenceRevision   *string
	ReviewOn           *string
}

func (p projectMemoryMetadataPatch) apply(entry *projectMemoryEntry, original projectMemoryEntry) error {
	if (p.EvidenceDocumentID == nil) != (p.EvidenceRevision == nil) {
		return invalid("Supply evidenceDocumentId and evidenceRevision together.")
	}
	entry.EvidenceDocumentID, entry.EvidenceRevision = original.EvidenceDocumentID, original.EvidenceRevision
	entry.ReviewOn = original.ReviewOn
	if p.EvidenceDocumentID != nil {
		entry.EvidenceDocumentID, entry.EvidenceRevision = *p.EvidenceDocumentID, *p.EvidenceRevision
	}
	if p.ReviewOn != nil {
		entry.ReviewOn = *p.ReviewOn
	}
	return validateProjectMemoryMetadata(*entry)
}

// 记忆文档及其改名副本不能反过来为新记忆背书。
func ordinaryProjectMemoryEvidence(doc *documentRecord) bool {
	root, _, _ := strings.Cut(doc.RelativePath, "/")
	return !strings.EqualFold(root, "ProjectMemory") && !strings.HasPrefix(doc.Title, strings.TrimPrefix(projectMemoryHeading, "# ")) &&
		(doc.Content == nil || !strings.Contains(*doc.Content, "<!-- lingshu-project-memory:v"))
}

// 在请求事务结束后调用。只读同空间、同来源的可用索引，传入路径只用于等值查找，不能直接用于打开文件。
func (a *App) projectMemoryEvidenceIndex(ctx context.Context, spaceID, sourceID, relative string, ids []string) ([]*documentRecord, error) {
	query := `SELECT d.id,d.relative_path,d.title,d.revision,s.path,s.name` + projectMemoryCenterFrom + " AND d.source_id=?"
	args := []any{spaceID, true, sourceID}
	if relative != "" {
		query += " AND d.relative_path=?"
		args = append(args, relative)
	} else {
		if len(ids) == 0 {
			return nil, nil
		}
		marks := make([]string, len(ids))
		for i, id := range ids {
			marks[i] = "?"
			args = append(args, id)
		}
		query += " AND d.id IN (" + strings.Join(marks, ",") + ")"
	}
	rows, err := a.store.DB.QueryContext(ctx, a.store.Query(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*documentRecord
	for rows.Next() {
		doc := &documentRecord{Document: Document{SourceID: sourceID, SpaceID: spaceID, Status: "ready"}}
		if err := rows.Scan(&doc.ID, &doc.RelativePath, &doc.Title, &doc.Revision, &doc.sourcePath, &doc.SourceName); err != nil {
			return nil, err
		}
		if ordinaryProjectMemoryEvidence(doc) {
			result = append(result, doc)
		}
	}
	return result, rows.Err()
}

func projectMemoryEvidenceMissing() error {
	return &APIError{Status: 404, Code: "project_memory_evidence_missing", Message: "Select an available, ordinary working document in this project directory."}
}

func (a *App) readProjectMemoryEvidence(r *Request, source *DocumentSource, documentID, revision, relativePath string) (*documentRecord, error) {
	if !source.Enabled || source.Status != "ready" || source.SpaceID != r.param("spaceId") {
		return nil, projectMemoryEvidenceMissing()
	}
	if relativePath != "" {
		if _, err := cleanDocumentPath(relativePath, false); err != nil || documentID != "" || revision != "" {
			return nil, invalid("Use a single indexed evidence path or an exact document ID and revision.")
		}
	} else if !validID(documentID) || !validDocumentRevision(revision) || revision != strings.ToLower(revision) {
		return nil, invalid("Use the exact evidence document ID and lowercase revision.")
	}
	ctx := r.HTTP.Context()
	docs, err := a.projectMemoryEvidenceIndex(ctx, source.SpaceID, source.ID, relativePath, []string{documentID})
	if err != nil {
		return nil, err
	}
	if len(docs) != 1 {
		return nil, projectMemoryEvidenceMissing()
	}
	doc := docs[0]
	indexed := doc.Revision
	err = a.readWorkingDocument(doc)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil || !ordinaryProjectMemoryEvidence(doc) {
		return nil, projectMemoryEvidenceMissing()
	}
	if doc.Revision != indexed || revision != "" && revision != doc.Revision {
		return nil, &APIError{Status: 409, Code: "project_memory_evidence_changed", Message: "The evidence revision changed. Rescan and compare the original before confirming."}
	}
	return doc, nil
}

func (a *App) validateProjectMemoryEvidence(r *Request, source *DocumentSource, entry projectMemoryEntry) error {
	if err := validateProjectMemoryMetadata(entry); err != nil {
		return err
	}
	if entry.EvidenceDocumentID == "" {
		return nil
	}
	doc, err := a.readProjectMemoryEvidence(r, source, entry.EvidenceDocumentID, entry.EvidenceRevision, "")
	if err == nil && strings.HasPrefix(entry.Source, "30-项目/") && doc.RelativePath != entry.Source {
		return &APIError{Status: 409, Code: "project_memory_evidence_changed", Message: "The evidence path changed. Check the original before confirming."}
	}
	return err
}

type projectMemoryEvidenceState struct {
	title, revision, path string
	stale                 bool
}

// 关联同一份资料的所有条目共用一次原件读取。只保留标题、修订和路径，不在检查结果中留存正文。
func (a *App) projectMemoryEvidenceStates(ctx context.Context, spaceID, sourceID string, ids []string, live bool) (map[string]projectMemoryEvidenceState, error) {
	states := make(map[string]projectMemoryEvidenceState, len(ids))
	for batch := range slices.Chunk(ids, 256) {
		docs, err := a.projectMemoryEvidenceIndex(ctx, spaceID, sourceID, "", batch)
		if err != nil {
			return nil, err
		}
		for _, doc := range docs {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			indexed := doc.Revision
			if live {
				err := a.readWorkingDocument(doc)
				visible := err == nil && ordinaryProjectMemoryEvidence(doc)
				doc.Content = nil
				if !visible {
					continue
				}
				doc.Title = strings.Clone(doc.Title)
			}
			states[doc.ID] = projectMemoryEvidenceState{title: doc.Title, revision: doc.Revision, path: doc.RelativePath, stale: indexed != doc.Revision}
		}
	}
	return states, ctx.Err()
}

// 文件写入与审批提交之间出现故障时，原件中可能已有待确认的预留条目。
// 原件移走后可人工忽略；若随后还原文件或历史版本，该预留 UUID 仍未获确认。
// 自动去重不代表原件存在未补记写入，不能据此屏蔽已确认的条目。
func (a *App) pendingProjectMemoryIndex(ctx context.Context, spaceID, sourceID string, projects []string) (map[string]map[string]bool, error) {
	index := map[string]map[string]bool{}
	for batch := range slices.Chunk(projects, 256) {
		marks := make([]string, len(batch))
		args := []any{spaceID, sourceID}
		for i, projectID := range batch {
			marks[i] = "?"
			args = append(args, projectID)
		}
		query := `SELECT project_id,entry_id FROM project_memory_candidates
            WHERE space_id=? AND source_id=? AND (status='pending' OR (status='ignored' AND resolution='manual'))
              AND project_id IN (` + strings.Join(marks, ",") + ")"
		rows, err := a.store.DB.QueryContext(ctx, a.store.Query(query), args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var projectID, entryID string
			if err := rows.Scan(&projectID, &entryID); err != nil {
				rows.Close()
				return nil, err
			}
			if index[projectID] == nil {
				index[projectID] = map[string]bool{}
			}
			index[projectID][entryID] = true
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return index, ctx.Err()
}

func (a *App) pendingProjectMemoryEntries(ctx context.Context, spaceID, sourceID, projectID string) (map[string]bool, error) {
	index, err := a.pendingProjectMemoryIndex(ctx, spaceID, sourceID, []string{projectID})
	return index[projectID], err
}

func (a *App) checkProjectMemory(ctx context.Context, spaceID, sourceID string, live bool, memories ...*projectMemoryDetail) error {
	projects := make([]string, len(memories))
	for i, memory := range memories {
		projects[i] = memory.ProjectID
	}
	pending, err := a.pendingProjectMemoryIndex(ctx, spaceID, sourceID, projects)
	if err != nil {
		return err
	}
	ids := []string{}
	seen := map[string]bool{}
	for _, memory := range memories {
		for _, entry := range memory.Entries {
			if id := entry.EvidenceDocumentID; id != "" && entry.State == "active" && !pending[memory.ProjectID][entry.ID] && !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	evidence, err := a.projectMemoryEvidenceStates(ctx, spaceID, sourceID, ids, live)
	if err != nil {
		return err
	}
	today := time.Now().UTC().Format(time.DateOnly)
	for _, memory := range memories {
		memory.Checks = projectMemoryChecks(memory.Entries, evidence, pending[memory.ProjectID], today)
	}
	return nil
}

// 先跨完整项目归组，避免搜索、类型或分页恰好隐藏互相矛盾的另一条记录。
func projectMemoryChecks(entries []projectMemoryEntry, evidence map[string]projectMemoryEvidenceState, pending map[string]bool, today string) map[string]projectMemoryCheck {
	type assertion struct{ kind, content string }
	first := map[string]assertion{}
	conflicts := map[string]bool{}
	for _, entry := range entries {
		// 未补记的条目不参与冲突判定，不能使已确认的同名记忆失效。
		if entry.State != "active" || pending[entry.ID] {
			continue
		}
		key := normalizedProjectMemoryText(entry.Title)
		current := assertion{entry.Kind, normalizedProjectMemoryText(entry.Content)}
		if other, ok := first[key]; ok && other != current {
			conflicts[key] = true
		}
		first[key] = current
	}
	checks := map[string]projectMemoryCheck{}
	for _, entry := range entries {
		if pending[entry.ID] {
			checks[entry.ID] = projectMemoryCheck{Issues: []string{"pending_recovery"}}
			continue
		}
		if entry.State != "active" {
			continue
		}
		check := projectMemoryCheck{Issues: []string{}}
		if entry.ReviewOn != "" && entry.ReviewOn <= today {
			check.Issues = append(check.Issues, "expired")
		}
		if conflicts[normalizedProjectMemoryText(entry.Title)] {
			check.Issues = append(check.Issues, "conflict")
		}
		if entry.EvidenceDocumentID != "" {
			doc, ok := evidence[entry.EvidenceDocumentID]
			if !ok {
				check.Issues = append(check.Issues, "evidence_missing")
			} else {
				check.DocumentTitle = doc.title
				if doc.stale || doc.revision != entry.EvidenceRevision || strings.HasPrefix(entry.Source, "30-项目/") && doc.path != entry.Source {
					check.Issues = append(check.Issues, "evidence_changed")
				}
			}
		}
		if len(check.Issues) > 0 || entry.EvidenceDocumentID != "" {
			checks[entry.ID] = check
		}
	}
	return checks
}
