package home

import (
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

func (a *App) loadProjectMemoryCandidate(r *Request) (*projectMemoryCandidate, error) {
	space, err := projectMemoryBrowserSpace(r)
	if err != nil {
		return nil, err
	}
	if !validID(r.param("id")) {
		return nil, missing()
	}
	query := "SELECT " + memoryCandidateColumns + memoryCandidateFrom + " AND c.id=?"
	c, err := scanMemoryCandidate(r.Q.QueryRowContext(r.HTTP.Context(), a.store.Query(query), space.ID, true, r.param("id")))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, missing()
	}
	return c, err
}

// 普通 Markdown、手改后格式损坏或尚未建立索引时，可以查看建议但不能接受。
// 原件不可读时保留错误，避免把未确认的结果误当作不存在。
func (a *App) candidateOriginal(d *documentRecord, projectID string) (*projectMemoryDetail, string, error) {
	memory, err := a.readCurrentProjectMemory(d, projectID)
	if err == nil {
		return memory, "", nil
	}
	var api *APIError
	if d.Content != nil && errors.As(err, &api) && (api.Code == "project_memory_format" || api.Code == "project_memory_unindexed") {
		return &projectMemoryDetail{}, api.Code, nil
	}
	return nil, "", err
}

// 只在待审且原文仍能找到预留 UUID 时标记。格式损坏或尚未索引时不得从原文推测审核内容。
func (c *projectMemoryCandidate) requiresRecovery(d *documentRecord) bool {
	return c.Status == "pending" && d.Content != nil && strings.Contains(*d.Content, c.reservedEntryID)
}

func (a *App) getProjectMemoryCandidate(r *Request) (*Response, error) {
	c, err := a.loadProjectMemoryCandidate(r)
	if err != nil {
		return nil, err
	}
	source, d, err := a.projectMemoryTarget(r, c.SourceID, c.ProjectID, false)
	if err != nil {
		return nil, err
	}
	return &Response{AfterTransaction: func() (*Response, error) {
		if err := r.HTTP.Context().Err(); err != nil {
			return nil, err
		}
		memory, issue, err := a.candidateOriginal(d, c.ProjectID)
		if err != nil {
			return nil, err
		}
		if len(memory.Entries) > 0 {
			if err := a.checkProjectMemory(r.HTTP.Context(), source.SpaceID, source.ID, true, memory); err != nil {
				return nil, err
			}
		}
		// 保留需复核的未退役条目供人工对照，同标题优先。复核标记仅用于本次响应。
		type comparedEntry struct {
			projectMemoryEntry
			Issues []string `json:"issues,omitempty"`
		}
		entries := make([]comparedEntry, 0, len(memory.Entries))
		for _, same := range []bool{true, false} {
			for _, entry := range memory.Entries {
				// 待补记条目只能作为原候选的恢复草稿。同题但 UUID 不同的正式条目仍参与比较。
				if c.Status == "pending" && entry.ID == c.reservedEntryID {
					continue
				}
				issues := memory.Checks[entry.ID].Issues
				if slices.Contains(issues, "pending_recovery") {
					issue = "project_memory_recovery_required"
					continue
				}
				if entry.State == "active" && strings.EqualFold(entry.Title, c.Title) == same {
					entries = append(entries, comparedEntry{entry, issues})
				}
			}
		}
		result := map[string]any{"candidate": c, "documentId": d.ID, "revision": d.Revision, "entries": entries, "readOnly": source.ReadOnly}
		if issue != "" {
			result["documentError"], result["readOnly"] = issue, true
		}
		if c.requiresRecovery(d) {
			result["recoveryRequired"] = true
			result["readOnly"] = true
			for _, entry := range memory.Entries {
				if entry.State == "active" && entry.ID == c.reservedEntryID {
					result["recoveryEntry"] = projectMemoryDraft{Kind: entry.Kind, Title: entry.Title, Content: entry.Content, Source: entry.Source, EvidenceDocumentID: entry.EvidenceDocumentID, EvidenceRevision: entry.EvidenceRevision, ReviewOn: entry.ReviewOn}
					result["readOnly"] = source.ReadOnly
					break
				}
			}
		}
		if memory.ProjectName != "" {
			result["projectName"] = memory.ProjectName
		}
		return ok(result), nil
	}}, nil
}

func (a *App) reviewProjectMemoryCandidate(r *Request) (*Response, error) {
	c, err := a.loadProjectMemoryCandidate(r)
	if err != nil {
		return nil, err
	}
	if c.Status != "pending" {
		return nil, conflict("This candidate has already been reviewed.")
	}
	var body, raw json.RawMessage
	if err := r.decode(&body); err != nil {
		return nil, err
	}
	var action string
	var expected, expectedID *string
	if err := decodeMemoryObject(body, map[string]any{"action": &action, "expectedDocumentId": &expectedID, "expectedRevision": &expected, "entry": &raw}); err != nil {
		return nil, err
	}
	if action == "ignore" && expectedID == nil && expected == nil && raw == nil {
		return a.ignoreProjectMemoryCandidate(r, c)
	}
	if action != "accept" || expected == nil || (*expected != "" && (!validDocumentRevision(*expected) || *expected != strings.ToLower(*expected))) {
		return nil, invalid("Use ignore alone or accept with an entry and the exact expectedRevision.")
	}
	// 人工修改正文不应意外解除依据。明确传成对空串或空日期才能清除。
	draft := projectMemoryDraft{EvidenceDocumentID: c.EvidenceDocumentID, EvidenceRevision: c.EvidenceRevision, ReviewOn: c.ReviewOn}
	fields := draft.fields()
	if err := decodeMemoryObject(raw, fields); err != nil {
		return nil, err
	}
	if err := checkProposalMetadataKeys(fields); err != nil {
		return nil, err
	}
	entry, err := draft.activeEntry(c.reservedEntryID)
	if err != nil {
		return nil, err
	}
	source, d, err := a.projectMemoryTarget(r, c.SourceID, c.ProjectID, true)
	if err != nil {
		return nil, err
	}
	if err := d.checkProjectMemoryIdentity(expectedID, *expected, true); err != nil {
		return nil, err
	}
	return a.writeProjectMemory(r, source, d, c.ProjectID, c.ProjectName, *expected, entry, c, nil)
}

func (a *App) ignoreProjectMemoryCandidate(r *Request, c *projectMemoryCandidate) (*Response, error) {
	_, d, err := a.projectMemoryTarget(r, c.SourceID, c.ProjectID, false)
	if err != nil {
		return nil, err
	}
	return &Response{AfterTransaction: func() (*Response, error) {
		if err := r.HTTP.Context().Err(); err != nil {
			return nil, err
		}
		// 文件落盘后索引事务可能回滚。持有 documentGate 直至核对原件并提交，不能把已落盘的条目标为忽略。
		if _, _, err := a.candidateOriginal(d, c.ProjectID); err != nil {
			return nil, err
		}
		// 即使手动修改破坏了格式或校验和，仍检查原始正文，避免误忽略待补索引的记录。
		if c.requiresRecovery(d) {
			return nil, conflict("This proposal is already in the project document. Reload and verify the saved entry before confirming it.")
		}
		return a.documentTransaction(r, func(rr *Request) (*Response, error) {
			return a.finishProjectMemoryReview(rr, c, "ignored", "", "")
		})
	}}, nil
}

func (a *App) finishProjectMemoryReview(r *Request, c *projectMemoryCandidate, status, documentID, revision string) (*Response, error) {
	// 记录自动判定与人工审核的区别，不能把自动接受归因于人工确认。
	reviewer := r.User.ID
	if r.Bearer {
		reviewer = "Home"
	} else {
		c.Resolution = "manual"
	}
	// 接受时与文档索引、活动在同一事务中提交。此处的 r.param("id") 已经是文档 ID。
	result, err := r.Q.ExecContext(r.HTTP.Context(), a.store.Query(`UPDATE project_memory_candidates
		SET status=?,resolution=?,reviewed_by=?,reviewed_at=?,document_id=?,document_revision=?
		WHERE id=? AND space_id=? AND source_id=? AND project_id=? AND entry_id=? AND status='pending'`),
		status, c.Resolution, reviewer, documentActivityStamp(time.Now()), documentID, revision, c.ID, r.param("spaceId"), c.SourceID, c.ProjectID, c.reservedEntryID)
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, conflict("This candidate has already been reviewed.")
	}
	c.Status = status
	if status == "accepted" {
		c.DocumentID, c.EntryID = documentID, c.reservedEntryID
	}
	receipt := c.receipt()
	if status == "accepted" && !r.Bearer {
		receipt["revision"] = revision
	}
	return ok(receipt), nil
}
