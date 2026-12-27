package home

import (
	"context"
	"slices"
	"strings"
)

type projectMemoryCenterItem struct {
	ProjectID    string `json:"projectId"`
	ProjectName  string `json:"projectName,omitempty"`
	SourceID     string `json:"sourceId"`
	SourceName   string `json:"sourceName"`
	DocumentID   string `json:"documentId"`
	Revision     string `json:"revision"`
	ActiveCount  int    `json:"activeCount"`
	RetiredCount int    `json:"retiredCount"`
	ReviewCount  int    `json:"reviewCount"`
	ReadOnly     bool   `json:"readOnly"`
}

func (item projectMemoryCenterItem) matches(q string) bool {
	// 源 ID 为随机十六进制，短字母子串会误中大量无关来源。
	return q == "" || strings.Contains(item.ProjectID, q) || item.SourceID == q ||
		strings.Contains(strings.ToLower(item.ProjectName), q) || strings.Contains(strings.ToLower(item.SourceName), q)
}

const projectMemoryCenterFrom = ` FROM documents d
    JOIN document_sources s ON s.id=d.source_id AND s.space_id=d.space_id
    WHERE d.space_id=? AND s.enabled=? AND s.status='ready' AND d.status='ready'`

func (a *App) listProjectMemoryCenter(r *Request) (*Response, error) {
	space, err := projectMemoryBrowserSpace(r)
	if err != nil {
		return nil, err
	}
	q, offset, limit, err := projectMemoryPageQuery(r)
	if err != nil {
		return nil, err
	}
	scope, err := projectMemoryScopeQuery(r)
	if err != nil {
		return nil, err
	}
	pending, err := a.projectMemoryPendingCount(r, space.ID, scope)
	if err != nil {
		return nil, err
	}

	reviewOnly := false
	if values, ok := r.HTTP.URL.Query()["reviewOnly"]; ok {
		if len(values) != 1 || values[0] != "true" && values[0] != "false" {
			return nil, invalid("Use true or false for reviewOnly.")
		}
		reviewOnly = values[0] == "true"
	}
	ctx := r.HTTP.Context()
	projects, err := a.projectMemoryIndex(r, space.ID, q, scope, "")
	if err != nil {
		return nil, err
	}
	return &Response{AfterTransaction: func() (*Response, error) {
		items := make([]projectMemoryCenterItem, 0, limit)
		total := 0
		// search_text 是上次建立索引时的完整工作原文。每批最多 16 份，各不超过 1 MiB。
		// 在释放数据库连接后逐份校验。打开详情时由原有接口重新读取文件。
		for batch := range slices.Chunk(projects, 16) {
			summaries, err := a.projectMemorySummaries(ctx, space.ID, q, batch)
			if err != nil {
				return nil, err
			}
			for _, item := range summaries {
				if reviewOnly && item.ReviewCount == 0 {
					continue
				}
				if total >= offset && len(items) < limit {
					items = append(items, item)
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
		return ok(map[string]any{"items": items, "total": total, "nextOffset": next, "pendingCount": pending}), nil
	}}, nil
}

func (a *App) projectMemoryIndex(r *Request, spaceID, q string, scope projectMemoryScopeKey, evidenceID string) ([]projectMemoryCenterItem, error) {
	// 先在授权快照里按路径筛出项目，避免普通文档的分页截断目录。此处不取正文或发布快照。
	ctx := r.HTTP.Context()
	query := `SELECT d.id,d.source_id,s.name,d.relative_path,d.title,d.revision,s.read_only` + projectMemoryCenterFrom
	args := []any{spaceID, true}
	if scope.SourceID != "" {
		query += " AND d.source_id=?"
		args = append(args, scope.SourceID)
	}
	if scope.ProjectID != "" {
		query += " AND d.relative_path=?"
		args = append(args, projectMemoryPathPrefix+scope.ProjectID+".md")
	} else {
		query += " AND d.relative_path LIKE ?"
		args = append(args, projectMemoryPathPrefix+"%.md")
	}
	if evidenceID != "" {
		query += " AND d.search_text LIKE ?"
		args = append(args, "%\n"+projectMemoryEvidenceLabel+evidenceID+"%")
	}
	rows, err := r.Q.QueryContext(ctx, a.store.Query(query+" ORDER BY d.updated_at DESC,d.id"), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var projects []projectMemoryCenterItem
	for rows.Next() {
		var item projectMemoryCenterItem
		var relative, title string
		if err := rows.Scan(&item.DocumentID, &item.SourceID, &item.SourceName, &relative, &title, &item.Revision, &item.ReadOnly); err != nil {
			return nil, err
		}
		key, ok := indexedProjectMemoryKey(relative)
		if !ok {
			continue
		}
		item.ProjectID = key
		// 索引标题前 160 字符包含完整项目名，精确筛选留到校验正文之后。
		if item.matches(q) || strings.Contains(strings.ToLower(title), q) {
			projects = append(projects, item)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return projects, nil
}

// 目录包括关联状态都以工作索引为准。同批同源的依据合并查询，避免每条记忆单独访问数据库。
func (a *App) projectMemorySummaries(ctx context.Context, spaceID, q string, batch []projectMemoryCenterItem) ([]projectMemoryCenterItem, error) {
	bodies, err := a.projectMemoryCenterBodies(ctx, spaceID, batch)
	if err != nil {
		return nil, err
	}
	bySource := map[string][]*projectMemoryDetail{}
	details := map[string]*projectMemoryDetail{}
	var items []projectMemoryCenterItem
	for _, item := range batch {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		body, ok := bodies[item.DocumentID]
		if !ok {
			continue
		}
		memory, err := parseProjectMemory(item.ProjectID, body)
		if err != nil {
			continue
		}
		item.ProjectName = memory.ProjectName
		if !item.matches(q) {
			continue
		}
		// 名称可以是正文的子串，避免返回时保留整份工作原文。
		item.ProjectName = strings.Clone(item.ProjectName)
		items = append(items, item)
		details[item.DocumentID] = memory
		bySource[item.SourceID] = append(bySource[item.SourceID], memory)
	}
	for sourceID, memories := range bySource {
		if err := a.checkProjectMemory(ctx, spaceID, sourceID, false, memories...); err != nil {
			return nil, err
		}
	}
	for i := range items {
		item := &items[i]
		memory := details[item.DocumentID]
		for _, entry := range memory.Entries {
			// 一个条目只归入一类。需复核项不参与默认检索，多项问题也只计一次。
			switch {
			case len(memory.Checks[entry.ID].Issues) > 0:
				item.ReviewCount++
			case entry.State == "active":
				item.ActiveCount++
			default:
				item.RetiredCount++
			}
		}
	}
	return items, nil
}

func (a *App) projectMemoryCenterBodies(ctx context.Context, spaceID string, batch []projectMemoryCenterItem) (map[string]string, error) {
	expected := make(map[string]projectMemoryCenterItem, len(batch))
	args := []any{spaceID, true}
	marks := make([]string, len(batch))
	for i, item := range batch {
		expected[item.DocumentID] = item
		args = append(args, item.DocumentID)
		marks[i] = "?"
	}
	rows, err := a.store.DB.QueryContext(ctx, a.store.Query(`SELECT d.id,d.source_id,d.relative_path,d.revision,d.search_text`+
		projectMemoryCenterFrom+" AND d.id IN ("+strings.Join(marks, ",")+")"), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	bodies := make(map[string]string, len(batch))
	for rows.Next() {
		var id, source, relative, revision, body string
		if err := rows.Scan(&id, &source, &relative, &revision, &body); err != nil {
			return nil, err
		}
		// 两次读取之间发生移动、修订或解绑时，避免拼接不同版本的目录信息。
		item := expected[id]
		if source == item.SourceID && relative == projectMemoryPathPrefix+item.ProjectID+".md" && revision == item.Revision {
			bodies[id] = body
		}
	}
	return bodies, rows.Err()
}
