package home

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// 目录名是单个相对路径分量。中文目录使用稳定键，不接受调用方把任意目录绑定到已有项目。
// 展示名和工作目录的变化不改变键，跨空间、跨来源的同名目录仍由 sourceID 隔离。
func memoryFolderKey(folder string) string {
	lower := strings.ToLower(folder)
	if projectMemoryID.MatchString(lower) && !strings.HasPrefix(lower, "folder-") {
		return lower
	}
	return "folder-" + documentHash([]byte(lower))[:24]
}

func validMemoryFolder(projectID, folder string) bool {
	return validProjectMemoryName(folder) && folder != "." && folder != ".." &&
		!strings.EqualFold(folder, "ProjectMemory") && memoryFolderKey(folder) == projectID && checkMemorySensitive(folder) == nil
}

func memoryEvidenceFolder(projectID, name string) string {
	if validMemoryFolder(projectID, name) {
		return name
	}
	return projectID
}

func memoryFolderContains(folder, path string) bool {
	root, tail, _ := strings.Cut(path, "/")
	owner, rest, ok := strings.Cut(tail, "/")
	if root != "30-项目" || !ok || strings.ToLower(owner) != strings.ToLower(folder) || !isMarkdownPath(rest) {
		return false
	}
	for _, part := range strings.Split(rest, "/") {
		if part == "" || part == "." || part == ".." || strings.EqualFold(part, "ProjectMemory") || part == "30-项目" {
			return false
		}
	}
	return true
}

// 线索与核对通过的陈述分开。复杂文档只给出索引路径，不把命中片段变成无条件结论。
type memoryEvidenceResult struct {
	Status     string               `json:"status"`
	Items      []projectMemoryDraft `json:"items"`
	References []string             `json:"references,omitempty"`
}

const memoryDiscoveryLimit = 12

func (a *App) discoverProjectEvidence(r *Request, source *DocumentSource, projectID, folder, q string, exact bool) (memoryEvidenceResult, error) {
	out := memoryEvidenceResult{Status: "empty", Items: []projectMemoryDraft{}}
	ctx := r.HTTP.Context()
	q = strings.ToLower(strings.TrimSpace(q))
	if source.SpaceID != r.param("spaceId") || !source.Enabled || source.Status != "ready" {
		return out, projectMemoryEvidenceMissing()
	}
	if !validMemoryFolder(projectID, folder) || q == "" || utf8.RuneCountInString(q) > 120 || checkMemorySensitive(q) != nil {
		return out, invalid("Use a matching project folder and a short, non-sensitive search term.")
	}
	// 只用授权来源的索引查同目录。完整前缀和字面量转义避免 alpha、alpha-2、a_b 互相命中。
	escape := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace
	// SQLite 的 LOWER 只折叠 ASCII，目录或查询词内有大小写变体时先粗筛，再用 Go 核对。
	// 普通中文、数字和转义后的下划线仍按原字符匹配。
	pattern := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r > unicode.MaxASCII && unicode.ToLower(r) != unicode.ToUpper(r) {
				return '_'
			}
			return r
		}, escape(s))
	}
	prefix := pattern("30-项目/" + strings.ToLower(folder) + "/")
	term := "%" + pattern(q) + "%"
	pathTerm := term
	if exact {
		// SQL 只作粗筛，不能漏掉同一主题的重复空白、换行或非 ASCII 大小写。
		// SQLite 的 LOWER 只处理 ASCII，最终仍由 Go 的主题归一规则精确比较。
		parts := strings.FieldsFunc(q, func(r rune) bool {
			return unicode.IsSpace(r) || r > unicode.MaxASCII && unicode.ToLower(r) != unicode.ToUpper(r)
		})
		for i, part := range parts {
			parts[i] = escape(part)
		}
		term = "%" + strings.Join(parts, "%") + "%"
		pathTerm = ""
	}
	// 这两个 Unicode 字符会被 Go 转为 ASCII；SQLite 的 LOWER 会保留原字符。
	// 补齐 SQL 粗筛，否则仅按常规拼写检索可能漏掉同一项目或同题的另一份原件。
	const foldedPath = "REPLACE(REPLACE(LOWER(d.relative_path),'İ','i'),'K','k')"
	const foldedText = "REPLACE(REPLACE(LOWER(d.search_text),'İ','i'),'K','k')"
	query := `SELECT d.id,d.relative_path,d.title,d.revision,s.path,s.name,length(d.search_text)` + projectMemoryCenterFrom +
		` AND d.source_id=? AND ` + foldedPath + ` LIKE ? ESCAPE '!'
		AND (` + foldedText + ` LIKE ? ESCAPE '!' OR ` + foldedPath + ` LIKE ? ESCAPE '!')
		ORDER BY d.relative_path,d.id LIMIT ?`
	rows, err := a.store.DB.QueryContext(ctx, a.store.Query(query), source.SpaceID, true, source.ID, prefix+"%", term, pathTerm, memoryDiscoveryLimit+1)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	var docs []*documentRecord
	count := 0
	for rows.Next() {
		d := &documentRecord{Document: Document{SourceID: source.ID, SpaceID: source.SpaceID, Status: "ready"}}
		var size int
		if err := rows.Scan(&d.ID, &d.RelativePath, &d.Title, &d.Revision, &d.sourcePath, &d.SourceName, &size); err != nil {
			return out, err
		}
		count++
		if !memoryFolderContains(folder, d.RelativePath) || !ordinaryProjectMemoryEvidence(d) {
			continue
		}
		if checkMemorySensitive(d.Title, d.RelativePath) != nil {
			if exact {
				out.Status = "narrow"
				return out, nil
			}
			continue
		}
		if len(out.References) < 4 {
			out.References = append(out.References, d.RelativePath)
		}
		if size > 0 && size <= 32768 {
			docs = append(docs, d)
		} else if exact {
			out.Status = "narrow"
			return out, nil
		}
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	if count > memoryDiscoveryLimit {
		out.Status = "narrow"
		return out, nil
	}
	seen := map[string]bool{}
	for _, doc := range docs {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		indexed := doc.Revision
		if err := a.readWorkingDocument(doc); err != nil || doc.Revision != indexed || doc.Content == nil {
			out.Items, out.Status = []projectMemoryDraft{}, "changed"
			return out, nil
		}
		body := *doc.Content
		if !ordinaryProjectMemoryEvidence(doc) {
			continue
		}
		if exact && !strings.Contains(normalizedProjectMemoryText(body), normalizedProjectMemoryText(q)) {
			continue
		}
		items, reason := projectMemoryStatements(body, "")
		if reason != "" || checkMemorySensitive(body) != nil {
			if exact {
				out.Status, out.Items = "narrow", []projectMemoryDraft{}
				return out, nil
			}
			continue
		}
		hasTitle := false
		titleHit := strings.Contains(strings.ToLower(doc.Title), q) || strings.Contains(strings.ToLower(doc.RelativePath), q)
		for _, item := range items {
			key := normalizedProjectMemoryText(item.Title)
			if exact && key != normalizedProjectMemoryText(q) || !exact && !titleHit && !strings.Contains(key, q) && !strings.Contains(strings.ToLower(item.Content), q) {
				continue
			}
			hasTitle = true
			if seen[key] {
				out.Status, out.Items = "ambiguous", []projectMemoryDraft{}
				return out, nil
			}
			seen[key] = true
			if len(seen) > 8 {
				out.Status, out.Items = "narrow", []projectMemoryDraft{}
				return out, nil
			}
			item.Source, item.EvidenceDocumentID, item.EvidenceRevision = doc.RelativePath, doc.ID, doc.Revision
			if bounded(item.Title, "title", 120) != nil || bounded(item.Content, "content", 4000) != nil || bounded(item.Source, "source", 512) != nil {
				continue
			}
			entry := projectMemoryEntry{Kind: item.Kind, Title: item.Title, Content: item.Content}
			if check := matchProjectMemoryEvidence(entry, body); check == "verified_document" {
				out.Items = append(out.Items, item)
			} else if check == "conflict" {
				out.Status, out.Items = "ambiguous", []projectMemoryDraft{}
				return out, nil
			}
		}
		// 主题也可能作为其他段落的行首标签或文档标题出现，不得借此绕过同题检查。
		if exact && !hasTitle {
			wanted := normalizedProjectMemoryText(q)
			for line := range strings.Lines(body) {
				text, _ := memoryDecisionLabel(strings.TrimSpace(strings.TrimLeft(line, "# ")))
				label, _, _ := splitMemoryLabel(text)
				if normalizedProjectMemoryText(label) == wanted || normalizedProjectMemoryText(text) == wanted {
					out.Status, out.Items = "ambiguous", []projectMemoryDraft{}
					return out, nil
				}
			}
		}
	}
	if len(out.Items) > 0 {
		out.Status = "matched"
	}
	return out, nil
}

func (a *App) attachProjectEvidence(r *Request, source *DocumentSource, projectID, folder, q string, result map[string]any) error {
	if utf8.RuneCountInString(q) < 2 {
		return invalid("Use at least two characters to search for evidence.")
	}
	found, err := a.discoverProjectEvidence(r, source, projectID, folder, q, false)
	if err != nil {
		return err
	}
	// 用值或版本检索到一个主题时，另一份给出相反值的材料未必含这个词。
	// 核对完整主题后才能返回陈述。提议时仍会再读原件，并核对锁定的修订。
	for _, item := range found.Items {
		full, err := a.discoverProjectEvidence(r, source, projectID, folder, item.Title, true)
		if err != nil {
			return err
		}
		if full.Status != "matched" || len(full.Items) != 1 || full.Items[0] != item {
			found.Status = full.Status
			if found.Status == "matched" || found.Status == "empty" {
				found.Status = "changed"
			}
			found.Items = []projectMemoryDraft{}
			break
		}
	}
	result["evidence"] = found
	return nil
}
