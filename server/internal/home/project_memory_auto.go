package home

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// 只能使用 Owner 为受信服务单独选择的三项权限。旧版 all、混合权限和来源令牌都不能证明运行结果。
func (r *Request) canAttestProjectMemoryRun() bool {
	return r.Bearer && r.User != nil && r.User.Role == "Owner" && r.TokenSourceID == "" && len(r.AllowedActions) == 3 &&
		r.AllowedActions["documents:read"] && r.AllowedActions["documents:propose"] && r.AllowedActions["documents:attest"]
}

func (p *projectMemoryProposal) applyRunReceipt(raw json.RawMessage) error {
	var runID, provider, completed string
	var revision int64
	if err := decodeMemoryObject(raw, map[string]any{"runId": &runID, "provider": &provider, "completedAt": &completed, "projectRevision": &revision}); err != nil {
		return err
	}
	const layout = "2006-01-02T15:04:05.000Z"
	stamp, err := time.Parse(layout, completed)
	if err != nil || stamp.Year() < 1 || stamp.Format(layout) != completed || stamp.After(time.Now()) ||
		!projectMemoryEntryID.MatchString(runID) || provider != "codex" && provider != "agy" || revision < 1 || revision > 9007199254740991 {
		return invalid("Provide a valid run UUID, provider, UTC completion time in milliseconds and positive project revision.")
	}
	// 终态由持有专用凭据的 AgentOS 服务核验。这里只记录收到回复，不接收模型内容、结论或验收判断。
	p.runID = runID
	p.Kind = "fact"
	p.Title = fmt.Sprintf("会话 %s 收到 %s 回复", runID, provider)
	p.Content = fmt.Sprintf("回复时间 %s，项目修订 %d。", completed, revision)
	p.Source = "AgentOS"
	return nil
}

// 进入此处时请求的授权事务已提交，documentGate 仍覆盖原件核对、写入与审核回执。
func (a *App) resolveProjectMemoryProposal(r *Request, source *DocumentSource, d *documentRecord, c *projectMemoryCandidate, entry projectMemoryEntry) (*Response, error) {
	if err := r.HTTP.Context().Err(); err != nil {
		return nil, err
	}
	resolution := a.checkProjectMemoryProposal(r, source, d, c, &entry)
	if err := r.HTTP.Context().Err(); err != nil {
		return nil, err
	}
	if resolution == "verified_document" || resolution == "verified_run" {
		c.Resolution = resolution
		response, err := a.writeProjectMemory(r, source, d, c.ProjectID, c.ProjectName, d.Revision, entry, c, nil)
		// 自动写入也经过同一份证据回读和文档 CAS。核对后文件改变时保留原始候选，不追着新修订重写。
		for err == nil && response != nil && response.AfterTransaction != nil {
			response, err = response.AfterTransaction()
		}
		if err == nil {
			return response, nil
		}
		if r.DocumentFileChanged || r.HTTP.Context().Err() != nil {
			return nil, err
		}
		resolution = memoryVerificationFailure(err)
	}
	c.Resolution = resolution
	if resolution == "verification_failed" {
		// 初始事务已经留下此安全状态，绝不尝试再次落盘。
		return ok(c.receipt()), nil
	}
	return a.documentTransaction(r, func(rr *Request) (*Response, error) {
		if resolution == "duplicate" {
			return a.finishProjectMemoryReview(rr, c, "ignored", "", "")
		}
		res, err := rr.Q.ExecContext(rr.HTTP.Context(), a.store.Query(`UPDATE project_memory_candidates SET resolution=?
			WHERE id=? AND space_id=? AND source_id=? AND status='pending'`), resolution, c.ID, source.SpaceID, source.ID)
		if err != nil {
			return nil, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return nil, err
		}
		if n != 1 {
			return nil, conflict("This proposal has already been reviewed.")
		}
		return ok(c.receipt()), nil
	})
}

func memoryVerificationFailure(err error) string {
	var api *APIError
	if errors.As(err, &api) {
		switch api.Code {
		case "project_memory_evidence_missing", "project_memory_evidence_changed":
			return "evidence_changed"
		case "document_version_conflict", "conflict":
			return "conflict"
		}
	}
	return "verification_failed"
}

func (a *App) checkProjectMemoryProposal(r *Request, source *DocumentSource, d *documentRecord, c *projectMemoryCandidate, entry *projectMemoryEntry) string {
	today := time.Now().UTC().Format(time.DateOnly)
	if entry.ReviewOn != "" && entry.ReviewOn <= today {
		return "expired"
	}
	// 保留 d 的原始索引状态，不能将磁盘回读结果误当作已经验证的工作索引。
	current := *d
	memory, err := a.readCurrentProjectMemory(&current, c.ProjectID)
	if err != nil || d.ID != "" && (d.Status != "ready" || current.Revision != d.Revision) {
		return "verification_failed"
	}
	// 未补记的预留 UUID 已出现在原件时，不能作为正式条目去重或继续追加，须先完成原候选恢复。
	if len(memory.Entries) > 0 {
		pending, err := a.pendingProjectMemoryEntries(r.HTTP.Context(), source.SpaceID, source.ID, c.ProjectID)
		if err != nil {
			return "verification_failed"
		}
		for _, old := range memory.Entries {
			if pending[old.ID] {
				return "verification_failed"
			}
		}
	}
	// 展示名在后续请求中可省略。仅复用与已验证项目键相符的目录名，绝不能借展示名改绑项目。
	folder := memoryEvidenceFolder(c.ProjectID, c.ProjectName)
	if !validMemoryFolder(c.ProjectID, folder) {
		folder = memoryEvidenceFolder(c.ProjectID, memory.ProjectName)
	}
	if !validMemoryFolder(c.ProjectID, folder) && strings.HasPrefix(entry.Source, "30-项目/") {
		name, _, _ := strings.Cut(strings.TrimPrefix(entry.Source, "30-项目/"), "/")
		folder = memoryEvidenceFolder(c.ProjectID, name)
	}
	key := normalizedProjectMemoryText(entry.Title)
	var previous *projectMemoryEntry
	retired, oldRevision, oldValue := false, false, false
	for i := range memory.Entries {
		old := &memory.Entries[i]
		if normalizedProjectMemoryText(old.Title) != key {
			continue
		}
		if old.State != "active" {
			retired = true
			if old.EvidenceDocumentID == entry.EvidenceDocumentID && old.EvidenceRevision == entry.EvidenceRevision {
				oldRevision = true
			}
			if old.Kind == entry.Kind && normalizedProjectMemoryText(old.Content) == normalizedProjectMemoryText(entry.Content) {
				oldValue = true
			}
			continue
		}
		if previous != nil || old.Kind != entry.Kind {
			return "conflict"
		}
		previous = old
	}
	if previous == nil && retired {
		return "conflict"
	}
	if previous != nil {
		if previous.ReviewOn != "" && previous.ReviewOn <= today {
			return "expired"
		}
		same := normalizedProjectMemoryText(previous.Content) == normalizedProjectMemoryText(entry.Content)
		if same {
			if err := a.validateProjectMemoryEvidence(r, source, *previous); err == nil {
				return "duplicate"
			} else if entry.EvidenceDocumentID == "" || memoryVerificationFailure(err) != "evidence_changed" {
				return memoryVerificationFailure(err)
			}
		}
		// 只有调用方明确锁定同一依据的新修订时，才可能退役旧值。纯文本、路径和运行回执不能替换。
		if oldRevision || oldValue && !same || entry.Kind == "question" || previous.Title != entry.Title ||
			entry.EvidenceDocumentID == "" || previous.EvidenceDocumentID != entry.EvidenceDocumentID ||
			previous.EvidenceRevision == entry.EvidenceRevision || previous.Source != entry.Source ||
			previous.ReviewOn != entry.ReviewOn || !memoryFolderContains(folder, entry.Source) {
			return "conflict"
		}
	}
	if entry.Kind == "question" {
		return "question"
	}
	if c.runID != "" {
		return "verified_run"
	}
	path := ""
	var discovered *projectMemoryDraft
	if entry.EvidenceDocumentID == "" {
		if _, err := cleanDocumentPath(entry.Source, false); err == nil {
			path = entry.Source
		} else {
			// 显式路径、网址或伪造的路径不能降级成任意原件搜索。
			if isMarkdownPath(strings.TrimSpace(entry.Source)) || strings.ContainsAny(entry.Source, "\\/:?#\r\n") {
				return "needs_evidence"
			}
			match, reason := a.discoverProjectStatement(r, source, c.ProjectID, folder, entry.Title)
			if reason != "" {
				return reason
			}
			if match != nil {
				discovered = match
				if match.Kind != entry.Kind || match.Title != entry.Title || match.Content != entry.Content {
					return "conflict"
				}
				entry.EvidenceDocumentID, entry.EvidenceRevision = match.EvidenceDocumentID, match.EvidenceRevision
			} else {
				id, revision, reason := a.uniqueProjectMemoryEvidence(r, source, memory)
				if reason != "" {
					return reason
				}
				entry.EvidenceDocumentID, entry.EvidenceRevision = id, revision
			}
		}
	}
	doc, err := a.readProjectMemoryEvidence(r, source, entry.EvidenceDocumentID, entry.EvidenceRevision, path)
	if err != nil {
		var api *APIError
		if path != "" && errors.As(err, &api) && api.Code == "project_memory_evidence_missing" {
			return "needs_evidence"
		}
		return memoryVerificationFailure(err)
	}
	if previous != nil && (doc.RelativePath != previous.Source || !memoryFolderContains(folder, doc.RelativePath)) {
		return "conflict"
	}
	if strings.HasPrefix(entry.Source, "30-项目/") && entry.Source != doc.RelativePath {
		return "evidence_changed"
	}
	if strings.HasPrefix(doc.RelativePath, "30-项目/") {
		if !memoryFolderContains(folder, doc.RelativePath) || !validMemoryFolder(c.ProjectID, folder) {
			return "needs_evidence"
		}
		// 按话题再次检查，避免先用版本或路径缩小结果后略过了另一份互相矛盾的原件。
		if discovered == nil {
			var reason string
			discovered, reason = a.discoverProjectStatement(r, source, c.ProjectID, folder, entry.Title)
			if reason != "" {
				return reason
			}
		}
		if discovered == nil || discovered.EvidenceDocumentID != doc.ID || discovered.EvidenceRevision != doc.Revision {
			return "needs_evidence"
		}
	}
	result := matchProjectMemoryEvidence(*entry, *doc.Content)
	if result == "verified_document" {
		// 正式来源仅记录 Home 实际回读的相对路径，不照抄 AI 对出处的附加描述。
		entry.Source, entry.EvidenceDocumentID, entry.EvidenceRevision = doc.RelativePath, doc.ID, doc.Revision
		if !entry.valid() || checkMemorySensitive(entry.Source) != nil {
			return "needs_evidence"
		}
		if previous != nil {
			restored, err := a.priorEvidenceRevision(r, doc)
			if err != nil {
				return "verification_failed"
			}
			if restored || !a.unchangedAutomaticEntry(r, d, c.ProjectID, *previous) {
				return "conflict"
			}
			c.retire = previous
		}
	}
	return result
}

// 只复用当前项目既有关联。遇到多份不同的有效原件时由用户明确指定，不按命中顺序挑选。
func (a *App) uniqueProjectMemoryEvidence(r *Request, source *DocumentSource, memory *projectMemoryDetail) (string, string, string) {
	if err := a.checkProjectMemory(r.HTTP.Context(), source.SpaceID, source.ID, true, memory); err != nil {
		return "", "", "verification_failed"
	}
	var id, revision string
	for _, old := range memory.Entries {
		if old.State != "active" || old.Kind == "question" || old.EvidenceDocumentID == "" || len(memory.Checks[old.ID].Issues) > 0 {
			continue
		}
		if id != "" && (id != old.EvidenceDocumentID || revision != old.EvidenceRevision) {
			return "", "", "needs_evidence"
		}
		id, revision = old.EvidenceDocumentID, old.EvidenceRevision
	}
	if id == "" {
		return "", "", "needs_evidence"
	}
	return id, revision, ""
}
