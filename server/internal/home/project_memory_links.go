package home

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

type projectMemoryLink struct {
	ProjectID   string   `json:"projectId"`
	ProjectName string   `json:"projectName,omitempty"`
	DocumentID  string   `json:"documentId"`
	EntryID     string   `json:"entryId"`
	Title       string   `json:"title"`
	State       string   `json:"state"`
	Issues      []string `json:"issues,omitempty"`
}

func (a *App) listProjectMemoryLinks(r *Request) (*Response, error) {
	space, err := projectMemoryBrowserSpace(r)
	if err != nil {
		return nil, err
	}
	_, offset, limit, err := projectMemoryPageQuery(r)
	if err != nil {
		return nil, err
	}
	ids := r.HTTP.URL.Query()["documentId"]
	if len(ids) != 1 || !validID(ids[0]) {
		return nil, invalid("Supply the ID of one working document.")
	}
	ctx := r.HTTP.Context()
	target := &documentRecord{Document: Document{SpaceID: space.ID, ID: ids[0]}}
	query := "SELECT d.source_id,d.relative_path,d.title,d.revision,s.path" + projectMemoryCenterFrom + " AND d.id=?"
	err = r.Q.QueryRowContext(ctx, a.store.Query(query), space.ID, true, target.ID).Scan(&target.SourceID, &target.RelativePath, &target.Title, &target.Revision, &target.sourcePath)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, missing()
	}
	if err != nil {
		return nil, err
	}
	if !ordinaryProjectMemoryEvidence(target) {
		return nil, missing()
	}
	// 仅从同一来源的索引找到可能的关联。标题、正文中出现的 ID 不构成回链。
	projects, err := a.projectMemoryIndex(r, space.ID, "", projectMemoryScopeKey{SourceID: target.SourceID}, target.ID)
	if err != nil {
		return nil, err
	}
	return &Response{AfterTransaction: func() (*Response, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		indexedRevision := target.Revision
		if err := a.readWorkingDocument(target); err != nil || !ordinaryProjectMemoryEvidence(target) {
			return nil, missing()
		}
		// 回链只显示当前资料的引用。复用已读原件核对版本，冲突仍按完整项目计算。
		evidence := map[string]projectMemoryEvidenceState{
			target.ID: {revision: target.Revision, path: target.RelativePath, stale: indexedRevision != target.Revision},
		}
		today := time.Now().UTC().Format(time.DateOnly)
		keys := make([]string, len(projects))
		for i, project := range projects {
			keys[i] = project.ProjectID
		}
		pending, err := a.pendingProjectMemoryIndex(ctx, space.ID, target.SourceID, keys)
		if err != nil {
			return nil, err
		}
		items := make([]projectMemoryLink, 0, limit)
		total := 0
		for _, project := range projects {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			// 外部改动未重扫时，不展示已删除或已修改的旧关联。
			doc := &documentRecord{Document: Document{ID: project.DocumentID, SourceID: target.SourceID, SpaceID: space.ID,
				RelativePath: projectMemoryPathPrefix + project.ProjectID + ".md"}, sourcePath: target.sourcePath}
			if err := a.readWorkingDocument(doc); err != nil || doc.Revision != project.Revision {
				continue
			}
			memory, err := parseProjectMemory(project.ProjectID, *doc.Content)
			if err != nil {
				continue
			}
			checks := projectMemoryChecks(memory.Entries, evidence, pending[project.ProjectID], today)
			for _, entry := range memory.Entries {
				if entry.EvidenceDocumentID != target.ID || pending[project.ProjectID][entry.ID] {
					continue
				}
				if total >= offset && len(items) < limit {
					items = append(items, projectMemoryLink{
						ProjectID: project.ProjectID, ProjectName: strings.Clone(memory.ProjectName),
						DocumentID: project.DocumentID, EntryID: entry.ID, Title: strings.Clone(entry.Title), State: entry.State,
						Issues: checks[entry.ID].Issues,
					})
				}
				total++
			}
		}
		var next *int
		if end := offset + len(items); end < total {
			next = &end
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return ok(map[string]any{"items": items, "total": total, "nextOffset": next}), nil
	}}, nil
}
