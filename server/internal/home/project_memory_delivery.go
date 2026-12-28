package home

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// 只接受定位信息。接收方、分支和仓库身份由管理员在服务端绑定，提议不能携带任意正文、地址或凭据。
type deliveryQuery struct {
	Type, Repository, Branch, CommitID                         string
	WorkItemID, PRID, VersionID, BatchID, Outcome, IterationID string
	SourcePage, SourcePageSize                                 int
	ApplicationIDs                                             []string
}

type deliveryRepository struct {
	Project        string
	RepositoryID   string
	PRRepositoryID string
}

type deliverySettings struct {
	GateURL, GateToken                           string
	SourceID, ProjectID, ProposerTokenID, Branch string
	Repositories                                 map[string]deliveryRepository
}

type deliveryCheck struct {
	Query    deliveryQuery
	Settings deliverySettings
	Key      string
}

var (
	deliveryName   = regexp.MustCompile("^[a-z0-9][a-z0-9._-]{0,59}$")
	deliveryBranch = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._/-]{0,127}$")
	deliverySHA    = regexp.MustCompile("^[0-9a-f]{40}$")
	deliveryNumber = regexp.MustCompile("^[1-9][0-9]{0,14}$")
	deliveryRepoID = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")
)

func deliverySchema() map[string]any {
	text := func(pattern string) any { return map[string]any{"type": "string", "pattern": pattern} }
	id := text(deliveryRepoID.String())
	return integrationObjectSchema(map[string]any{
		"type":       map[string]any{"type": "string", "enum": []string{"git", "pr", "build"}},
		"repository": text(deliveryName.String()), "branch": text(deliveryBranch.String()), "commitId": text(deliverySHA.String()),
		"workItemId": text("^[1-9][0-9]{0,9}$"), "prId": text(deliveryNumber.String()), "versionId": id, "batchId": id,
		"outcome":        map[string]any{"type": "string", "enum": []string{"success", "failure"}},
		"iterationId":    id,
		"sourcePage":     map[string]any{"type": "integer", "minimum": 1, "maximum": 10000},
		"sourcePageSize": map[string]any{"type": "integer", "minimum": 1, "maximum": 120},
		"applicationIds": map[string]any{"type": "array", "items": id, "maxItems": 100, "uniqueItems": true},
	}, "type", "repository", "branch", "commitId")
}

func parseDelivery(raw json.RawMessage) (deliveryQuery, error) {
	q := deliveryQuery{Outcome: "success", IterationID: "-1", SourcePage: 1, SourcePageSize: 30}
	fields := map[string]any{"type": &q.Type, "repository": &q.Repository, "branch": &q.Branch, "commitId": &q.CommitID,
		"workItemId": &q.WorkItemID, "prId": &q.PRID, "versionId": &q.VersionID, "batchId": &q.BatchID, "outcome": &q.Outcome,
		"iterationId": &q.IterationID, "sourcePage": &q.SourcePage, "sourcePageSize": &q.SourcePageSize, "applicationIds": &q.ApplicationIDs}
	if err := decodeMemoryObject(raw, fields); err != nil {
		return q, err
	}
	bad := invalid("Use an exact repository, branch, full commit and the identifiers for one delivery type.")
	if !deliveryName.MatchString(q.Repository) || !deliveryBranch.MatchString(q.Branch) || !deliverySHA.MatchString(q.CommitID) || q.CommitID == strings.Repeat("0", 40) {
		return q, bad
	}
	// decodeMemoryObject 会删除调用方提供的字段。即使是默认值，也不得混入另一种证据的字段。
	_, omitWork := fields["workItemId"]
	_, omitPR := fields["prId"]
	if q.Type != "build" {
		for _, k := range []string{"versionId", "batchId", "outcome", "iterationId", "sourcePage", "sourcePageSize", "applicationIds"} {
			if _, ok := fields[k]; !ok {
				return q, bad
			}
		}
	}
	switch q.Type {
	case "git":
		if !omitPR || !omitWork && (!deliveryNumber.MatchString(q.WorkItemID) || len(q.WorkItemID) > 10) {
			return q, bad
		}
	case "pr":
		if !omitWork || !deliveryNumber.MatchString(q.PRID) {
			return q, bad
		}
	case "build":
		if !omitWork || !omitPR || !deliveryRepoID.MatchString(q.VersionID) || !deliveryRepoID.MatchString(q.BatchID) || q.Outcome != "success" && q.Outcome != "failure" ||
			!deliveryRepoID.MatchString(q.IterationID) || q.SourcePage < 1 || q.SourcePage > 10000 || q.SourcePageSize < 1 || q.SourcePageSize > 120 || len(q.ApplicationIDs) > 100 {
			return q, bad
		}
		slices.Sort(q.ApplicationIDs)
		for i, id := range q.ApplicationIDs {
			if !deliveryRepoID.MatchString(id) || i > 0 && id == q.ApplicationIDs[i-1] {
				return q, bad
			}
		}
		if len(q.ApplicationIDs) == 0 {
			q.ApplicationIDs = nil
		}
	default:
		return q, bad
	}
	return q, nil
}

// 只读取宿主指定的私有配置，不能从工作文档、客户端参数或重定向取得校验服务。
func readDeliverySettings(path string) (deliverySettings, error) {
	var s deliverySettings
	if path == "" {
		return s, forbidden()
	}
	bad := &APIError{Status: 503, Code: "delivery_unavailable", Message: "Check the server delivery verifier configuration."}
	info, err := os.Lstat(path)
	if err != nil || !filepath.IsAbs(path) || !info.Mode().IsRegular() || info.Size() > 128*1024 || info.Mode().Perm()&0077 != 0 {
		return s, bad
	}
	raw, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(raw, &s) != nil || s.GateToken == "" || strings.ContainsAny(s.GateToken, " \r\n\t") || !validID(s.SourceID) || !validID(s.ProposerTokenID) || !projectMemoryID.MatchString(s.ProjectID) || !deliveryBranch.MatchString(s.Branch) {
		return s, bad
	}
	u, err := url.Parse(s.GateURL)
	if err != nil || u.User != nil || u.Hostname() == "" || u.Path != "/mcp" || u.RawPath != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return s, bad
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "https" && (u.Scheme != "http" || !ip.IsLoopback() && !ip.IsPrivate()) {
		return s, bad
	}
	return s, nil
}

// 先生成待核验的固定事实以支持精确重放。通过实时核验之前绝不创建候选。
func (p *projectMemoryProposal) prepareDelivery(path string, raw json.RawMessage) (*deliveryCheck, error) {
	q, err := parseDelivery(raw)
	if err != nil {
		return nil, err
	}
	s, err := readDeliverySettings(path)
	if err != nil {
		return nil, err
	}
	repo, ok := s.Repositories[q.Repository]
	if !ok || p.SourceID != s.SourceID || p.ProjectID != s.ProjectID || !validMemoryFolder(p.ProjectID, p.ProjectName) || q.Branch != s.Branch {
		return nil, forbidden()
	}
	p.Kind = "fact"
	switch q.Type {
	case "git":
		if !deliveryRepoID.MatchString(repo.RepositoryID) || repo.Project == "" {
			return nil, forbidden()
		}
		p.Source = "Git"
		p.Title = q.Repository + " · Git " + q.CommitID[:16]
		p.Content = fmt.Sprintf("核验时远端分支 %s 指向提交 %s。", q.Branch, q.CommitID)
		if q.WorkItemID != "" {
			p.Title += " #" + q.WorkItemID
			p.Content += "该提交关联工作项 #" + q.WorkItemID + "。"
		}
	case "pr":
		if !deliveryRepoID.MatchString(repo.PRRepositoryID) {
			return nil, forbidden()
		}
		p.Source = "WXP PR"
		p.Title = q.Repository + " · PR #" + q.PRID
		p.Content = fmt.Sprintf("PR #%s 已将源提交 %s 合入 %s。", q.PRID, q.CommitID, q.Branch)
	case "build":
		p.Source = "WXP Build"
		batch := q.BatchID
		// 记忆主题不区分大小写，WXP 的机器标识却区分。仅在折叠或截短会丢信息时加上原标识的摘要。
		if strings.ToLower(batch) != batch || strings.ToLower(q.VersionID) != q.VersionID || len(q.Repository)+len(batch)+7 > 120 {
			key := sha256.Sum256([]byte(q.VersionID + "\x00" + batch))
			if len(batch) > 32 {
				batch = batch[:32] + "…"
			}
			batch += fmt.Sprintf(" · %x", key[:8])
		}
		p.Title = q.Repository + " · WXP " + batch
		outcome := "成功"
		if q.Outcome == "failure" {
			outcome = "失败"
		}
		p.Content = fmt.Sprintf("版本 %s 的批次 %s 中，%s 分支提交 %s 的模块构建%s。", q.VersionID, q.BatchID, q.Branch, q.CommitID, outcome)
	}
	canonical, _ := json.Marshal(q)
	p.runID = fmt.Sprintf("delivery:%x", sha256.Sum256(canonical))
	// 二次鉴权时，收件人或校验配置变化均使本次证明失效。临时比较值不会入库或回传。
	scope, _ := json.Marshal([]any{q, s.GateURL, s.GateToken, s.ProposerTokenID, s.SourceID, s.ProjectID, repo})
	return &deliveryCheck{Query: q, Settings: s, Key: fmt.Sprintf("%x", sha256.Sum256(scope))}, nil
}
