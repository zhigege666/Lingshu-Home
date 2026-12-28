package home

import "strings"

// 标题只负责定位。不同文档有同名陈述，或者检索结果不能完整检查时，不按相似度、时间或第一条取舍。
func (a *App) discoverProjectStatement(r *Request, source *DocumentSource, projectID, folder, title string) (*projectMemoryDraft, string) {
	if !validMemoryFolder(projectID, folder) || strings.ContainsAny(title, "\r\n") {
		return nil, "needs_evidence"
	}
	result, err := a.discoverProjectEvidence(r, source, projectID, folder, title, true)
	if err != nil {
		return nil, "verification_failed"
	}
	switch result.Status {
	case "matched":
		return &result.Items[0], ""
	case "empty":
		return nil, ""
	case "changed":
		return nil, "evidence_changed"
	case "ambiguous":
		return nil, "conflict"
	default:
		return nil, "needs_evidence"
	}
}

// 旧版可能从未入过记忆。只要原件记录能证明当前修订曾被换下或来自恢复，就不能当作新依据自动替换。
// 同一修订的改名和标签操作不代表内容回退。
func (a *App) priorEvidenceRevision(r *Request, d *documentRecord) (bool, error) {
	var seen bool
	query := `SELECT EXISTS (SELECT 1 FROM document_activity
		WHERE space_id=? AND source_id=? AND document_id=? AND
		((before_revision=? AND after_revision<>?) OR (action='restore' AND after_revision=?)))`
	err := a.store.DB.QueryRowContext(r.HTTP.Context(), a.store.Query(query), d.SpaceID, d.SourceID, d.ID, d.Revision, d.Revision, d.Revision).Scan(&seen)
	return seen, err
}

// 候选表记录的是调用方原始输入，不能证明采纳时实际写入的来源和正文。比对当时保存的完整条目，
// 原件历史已裁剪、文件被重建、曾经手动编辑或无法读取时，都不自动替换。
func (a *App) unchangedAutomaticEntry(r *Request, d *documentRecord, projectID string, old projectMemoryEntry) bool {
	var revision string
	query := `SELECT document_revision FROM project_memory_candidates
		WHERE space_id=? AND source_id=? AND project_id=? AND document_id=? AND entry_id=?
		AND status='accepted' AND resolution='verified_document'`
	if err := a.store.DB.QueryRowContext(r.HTTP.Context(), a.store.Query(query), d.SpaceID, d.SourceID, projectID, d.ID, old.ID).Scan(&revision); err != nil {
		return false
	}
	if revision == d.Revision {
		return true
	}
	file, err := documentHistoryPath(a, d.SourceID, d.ID, revision)
	if err != nil {
		return false
	}
	body, err := readDocumentHistoryFile(file)
	if err != nil || documentHash(body) != revision {
		return false
	}
	original, err := parseProjectMemory(projectID, string(body))
	if err != nil {
		return false
	}
	for _, entry := range original.Entries {
		if entry.ID == old.ID {
			return entry == old
		}
	}
	return false
}
