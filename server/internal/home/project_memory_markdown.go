package home

import (
	"bytes"
	"encoding/base64"
	"regexp"
	"strings"
)

var (
	projectMemoryID      = regexp.MustCompile("^[a-z0-9][a-z0-9_-]{0,95}$")
	projectMemoryName    = regexp.MustCompile(`^[\p{L}\p{M}\p{N} ._·()（）+#&-]{1,80}$`)
	projectMemoryEntryID = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")
)

// 项目键、显示名和写入条目均拦截常见凭据。保留旧文档已有条目的可读性。
// 不在错误中回显匹配值。机器识别有边界，用户仍需在保存前核对摘录。
var projectMemoryCredential = regexp.MustCompile(
	`(?i)-----BEGIN [^-\r\n]*PRIVATE KEY-----|\b[a-z][a-z0-9+.-]{0,31}://[^:@/\s?#]*:[^/\s?#]+@` +
		`|\bbearer\s+[\w+/=._~-]{4,}` +
		`|\b(?:cookie|set-cookie|authorization)\b["']?\s*[:=]\s*\S` +
		`|\b(?:[a-z0-9_]{1,100}_)?(?:api[_-]?key|access[_-]?token|refresh[_-]?token|password|passwd|token|secret|client[_-]?secret|authorization)\b["']?\s*[:=]\s*\S` +
		`|(?-i)\b(?:(?:lhp|lgt|lsc)_[\w-]{24,}|sk-[\w-]{12,}|gh[opsur]_[\w-]{12,}|github_pat_[\w-]{12,}|AIza[\w-]{20,}|eyJ[\w-]{8,}\.[\w-]{8,}\.[\w-]{6,})`,
)

var projectMemoryBasic = regexp.MustCompile("(?i)\\bbasic\\s+([a-z0-9+/]+={0,2})")

// 认证头由上面的规则直接拦截。独立的 Basic 也常见于英文标题，
// 只对长度可控的候选值检查凭据分隔符，不记录解码内容。
func containsBasicCredential(value string) bool {
	for _, match := range projectMemoryBasic.FindAllStringSubmatch(value, -1) {
		token := match[1]
		if len(token) > 1024 {
			return true
		}
		encoding := base64.RawStdEncoding
		if strings.HasSuffix(token, "=") {
			encoding = base64.StdEncoding
		}
		if decoded, err := encoding.DecodeString(token); err == nil && bytes.IndexByte(decoded, ':') >= 0 {
			return true
		}
	}
	return false
}

func checkMemorySensitive(fields ...string) error {
	for _, value := range fields {
		if projectMemoryCredential.MatchString(value) || containsBasicCredential(value) || strings.Contains(value, "[已隐藏]") {
			return &APIError{Status: 400, Code: "project_memory_sensitive", Message: "Remove credentials or masked text before saving project memory."}
		}
	}
	return nil
}

func validProjectMemoryName(name string) bool {
	return strings.TrimSpace(name) == name && projectMemoryName.MatchString(name)
}

type projectMemoryEntry struct {
	ID                 string `json:"id"`
	Kind               string `json:"kind"`
	Title              string `json:"title"`
	Content            string `json:"content"`
	Source             string `json:"source"`
	State              string `json:"state"`
	EvidenceDocumentID string `json:"evidenceDocumentId,omitempty"`
	EvidenceRevision   string `json:"evidenceRevision,omitempty"`
	ReviewOn           string `json:"reviewOn,omitempty"`
}

func (e projectMemoryEntry) valid() bool {
	text := func(s string, max int) bool {
		return strings.TrimSpace(s) != "" && bounded(s, "text", max) == nil
	}
	return projectMemoryEntryID.MatchString(e.ID) &&
		(e.Kind == "decision" || e.Kind == "fact" || e.Kind == "question") &&
		(e.State == "active" || e.State == "retired") &&
		text(e.Title, 120) && text(e.Content, 4000) && text(e.Source, 512) && validateProjectMemoryMetadata(e) == nil
}

// 字段用 Markdown 缩进代码块，空行和用户输入的标题、链接、注释都只作为原文。
// 完整性标记仅用于发现意外编辑。权限边界仍由空间、令牌、来源和文件修订提供。
var (
	projectMemoryIndent   = strings.NewReplacer("\r\n", "\r\n    ", "\n", "\n    ", "\r", "\r    ")
	projectMemoryUnindent = strings.NewReplacer("\r\n    ", "\r\n", "\n    ", "\n", "\r    ", "\r")
)

const projectMemoryHeading = "# Project memory · "
const projectMemoryEvidenceLabel = "**Evidence document** "
const projectMemoryRevisionLabel = "**Evidence revision** "
const projectMemoryReviewLabel = "**Review on** "

func projectMemoryMarkdown(projectID, name string, entries []projectMemoryEntry) string {
	var body strings.Builder
	body.WriteString(projectMemoryHeading)
	if name != "" {
		body.WriteString(name + " · ")
	}
	body.WriteString(projectID)
	for _, entry := range entries {
		body.WriteString("\n\n## " + entry.Kind + " · " + entry.State)
		body.WriteString("\n\n**Title**\n\n    " + projectMemoryIndent.Replace(entry.Title))
		body.WriteString("\n\n**Content**\n\n    " + projectMemoryIndent.Replace(entry.Content))
		body.WriteString("\n\n**Source**\n\n    " + projectMemoryIndent.Replace(entry.Source))
		body.WriteString("\n\n**Entry ID** " + entry.ID)
		// 附加行仍在同一个 ID 段内。无关联、无日期的旧条目逐字保留原格式和修订。
		if entry.EvidenceDocumentID != "" {
			body.WriteString("\n" + projectMemoryEvidenceLabel + entry.EvidenceDocumentID)
			body.WriteString("\n" + projectMemoryRevisionLabel + entry.EvidenceRevision)
		}
		if entry.ReviewOn != "" {
			body.WriteString("\n" + projectMemoryReviewLabel + entry.ReviewOn)
		}
	}
	digest := documentHash([]byte(body.String()))
	body.WriteString("\n\n<!-- lingshu-project-memory:v1 sha256:" + digest + " -->\n")
	return body.String()
}

func parseProjectMemory(projectID, body string) (*projectMemoryDetail, error) {
	invalidBody := &APIError{Status: 409, Code: "project_memory_format", Message: "The project memory file was edited, belongs to another project or has an unsupported format. Inspect it in Library before continuing."}
	// 空行分段。每项固定八段，正文空行也经过缩进，无法伪造新条目。
	parts := strings.Split(body, "\n\n")
	heading, ok := strings.CutPrefix(parts[0], projectMemoryHeading)
	if len(parts) < 10 || (len(parts)-2)%8 != 0 || !ok {
		return nil, invalidBody
	}
	// 原项目键必须完整匹配末尾，名称本身可以包含间隔号。旧标题按原样回编。
	name := ""
	if heading != projectID {
		name, ok = strings.CutSuffix(heading, " · "+projectID)
		if !ok || !validProjectMemoryName(name) || checkMemorySensitive(name) != nil {
			return nil, invalidBody
		}
	}
	field := func(s string) string {
		return projectMemoryUnindent.Replace(strings.TrimPrefix(s, "    "))
	}
	entries := make([]projectMemoryEntry, 0, (len(parts)-2)/8)
	seen := make(map[string]bool)
	for i := 1; i < len(parts)-1; i += 8 {
		kind, state, _ := strings.Cut(strings.TrimPrefix(parts[i], "## "), " · ")
		metadata := strings.SplitN(parts[i+7], "\n", 5)
		entry := projectMemoryEntry{
			Kind: kind, State: state, Title: field(parts[i+2]), Content: field(parts[i+4]), Source: field(parts[i+6]),
			ID: strings.TrimPrefix(metadata[0], "**Entry ID** "),
		}
		for _, line := range metadata[1:] {
			switch {
			case strings.HasPrefix(line, projectMemoryEvidenceLabel):
				entry.EvidenceDocumentID = strings.TrimPrefix(line, projectMemoryEvidenceLabel)
			case strings.HasPrefix(line, projectMemoryRevisionLabel):
				entry.EvidenceRevision = strings.TrimPrefix(line, projectMemoryRevisionLabel)
			case strings.HasPrefix(line, projectMemoryReviewLabel):
				entry.ReviewOn = strings.TrimPrefix(line, projectMemoryReviewLabel)
			default:
				return nil, invalidBody
			}
		}
		if !entry.valid() || seen[entry.ID] {
			return nil, invalidBody
		}
		seen[entry.ID] = true
		entries = append(entries, entry)
	}
	// 逐字回编可同时校验版本、各段标签、缩进和校验和，不丢弃文件里的额外说明。
	if projectMemoryMarkdown(projectID, name, entries) != body {
		return nil, invalidBody
	}
	return &projectMemoryDetail{ProjectID: projectID, ProjectName: name, Entries: entries}, nil
}

const projectMemoryPathPrefix = "ProjectMemory/project-"

type projectMemoryDetail struct {
	ProjectID   string                        `json:"projectId"`
	ProjectName string                        `json:"projectName,omitempty"`
	Entries     []projectMemoryEntry          `json:"entries"`
	Checks      map[string]projectMemoryCheck `json:"checks,omitempty"`
}

func projectMemoryForDocument(relative, body string) *projectMemoryDetail {
	name, ok := strings.CutPrefix(relative, projectMemoryPathPrefix)
	if !ok {
		return nil
	}
	projectID, ok := strings.CutSuffix(name, ".md")
	if !ok || !projectMemoryID.MatchString(projectID) {
		return nil
	}
	detail, _ := parseProjectMemory(projectID, body)
	return detail
}
