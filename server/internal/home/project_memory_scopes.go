package home

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"
)

// 资料源和项目键共同定位一个项目。名称可能重复，不参与精确匹配。
type projectMemoryScopeKey struct {
	SourceID  string `json:"sourceId"`
	ProjectID string `json:"projectId"`
}

type projectMemoryScope struct {
	projectMemoryScopeKey
	SourceName  string `json:"sourceName"`
	ProjectName string `json:"projectName,omitempty"`
}

func projectMemoryScopeQuery(r *Request) (projectMemoryScopeKey, error) {
	params := r.HTTP.URL.Query()
	scope := projectMemoryScopeKey{SourceID: params.Get("sourceId"), ProjectID: params.Get("projectId")}
	if params.Has("sourceId") && (len(params["sourceId"]) != 1 || !validID(scope.SourceID)) {
		return projectMemoryScopeKey{}, invalid("Supply one valid sourceId.")
	}
	if params.Has("projectId") && (len(params["projectId"]) != 1 || scope.SourceID == "" || !projectMemoryID.MatchString(scope.ProjectID) || checkMemorySensitive(scope.ProjectID) != nil) {
		return projectMemoryScopeKey{}, invalid("Supply a valid projectId with its sourceId.")
	}
	return scope, nil
}

func (scope projectMemoryScopeKey) filterCandidates(from string, args []any) (string, []any) {
	if scope.SourceID != "" {
		from += " AND c.source_id=?"
		args = append(args, scope.SourceID)
	}
	if scope.ProjectID != "" {
		from += " AND c.project_id=?"
		args = append(args, scope.ProjectID)
	}
	return from, args
}

func indexedProjectMemoryKey(relative string) (string, bool) {
	name, prefix := strings.CutPrefix(relative, projectMemoryPathPrefix)
	key, suffix := strings.CutSuffix(name, ".md")
	return key, prefix && suffix && projectMemoryID.MatchString(key) && checkMemorySensitive(key) == nil
}

// 此处只解析索引标题，不把标题当成已通过正文校验的凭据。名称本身可以包含分隔符。
func indexedProjectMemoryName(projectID, title string) (string, bool) {
	heading, ok := strings.CutPrefix(title, strings.TrimPrefix(projectMemoryHeading, "# "))
	if !ok {
		return "", false
	}
	if heading == projectID {
		return "", true
	}
	const separator = " · "
	split := strings.LastIndex(heading, separator)
	if split < 0 {
		return "", false
	}
	name, key := heading[:split], heading[split+len(separator):]
	// documentTitle 按 160 个字符截断。项目名称最多 80 个字符，只有末尾的键可能被截断。
	if key != projectID && !(utf8.RuneCountInString(title) == 160 && strings.HasPrefix(projectID, key)) {
		return "", false
	}
	if !validProjectMemoryName(name) || checkMemorySensitive(name) != nil {
		return "", false
	}
	return name, true
}

func (a *App) listProjectMemoryScopes(r *Request) (*Response, error) {
	space, err := projectMemoryBrowserSpace(r)
	if err != nil {
		return nil, err
	}
	// 工作目录与确认箱共用选项。未建档时取最近的非空建议名，包括只有历史候选的项目。
	// 两侧均只投影目录、项目和标题字段，不加载工作正文、发布快照或候选内容。
	query := `SELECT d.source_id,s.name,d.relative_path,d.title,'',''` + projectMemoryCenterFrom + `
        AND d.relative_path LIKE ?
        UNION ALL
        SELECT source_id,source_name,'','',project_id,project_name FROM (
            SELECT c.source_id,s.name AS source_name,c.project_id,c.project_name,
                ROW_NUMBER() OVER (PARTITION BY c.source_id,c.project_id
                    ORDER BY CASE WHEN c.project_name='' THEN 1 ELSE 0 END,c.created_at DESC,c.id DESC) AS position_in_project` +
		memoryCandidateFrom + `
        ) ranked WHERE position_in_project=1`
	rows, err := r.Q.QueryContext(r.HTTP.Context(), a.store.Query(query), space.ID, true, projectMemoryPathPrefix+"%.md", space.ID, true)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	unique := map[projectMemoryScopeKey]projectMemoryScope{}
	for rows.Next() {
		var item projectMemoryScope
		var relative, title string
		if err := rows.Scan(&item.SourceID, &item.SourceName, &relative, &title, &item.ProjectID, &item.ProjectName); err != nil {
			return nil, err
		}
		if relative != "" {
			var ok bool
			item.ProjectID, ok = indexedProjectMemoryKey(relative)
			if !ok {
				continue
			}
			item.ProjectName, ok = indexedProjectMemoryName(item.ProjectID, title)
			if !ok {
				continue
			}
		} else {
			if _, exists := unique[item.projectMemoryScopeKey]; exists {
				continue
			}
			if !projectMemoryID.MatchString(item.ProjectID) || checkMemorySensitive(item.ProjectID) != nil {
				continue
			}
			if item.ProjectName != "" && (!validProjectMemoryName(item.ProjectName) || checkMemorySensitive(item.ProjectName) != nil) {
				item.ProjectName = ""
			}
		}
		unique[item.projectMemoryScopeKey] = item
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	items := make([]projectMemoryScope, 0, len(unique))
	for _, item := range unique {
		items = append(items, item)
	}
	slices.SortFunc(items, func(a, b projectMemoryScope) int {
		return cmp.Or(strings.Compare(a.SourceName, b.SourceName), strings.Compare(a.SourceID, b.SourceID),
			strings.Compare(cmp.Or(a.ProjectName, a.ProjectID), cmp.Or(b.ProjectName, b.ProjectID)), strings.Compare(a.ProjectID, b.ProjectID))
	})
	return ok(map[string]any{"items": items}), nil
}
