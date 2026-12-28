package home

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

var deliveryUnavailable = &APIError{Status: 503, Code: "delivery_unavailable", Message: "The read-only source could not confirm the delivery. This check did not create a proposal."}
var deliveryUnconfirmed = &APIError{Status: 409, Code: "delivery_unconfirmed", Message: "The repository, commit or final result is unconfirmed. This check did not create a proposal."}

// 与浏览器和外部数据源的代理设置隔离，不转发入站身份，也不跟随重定向。
var deliveryClient = &http.Client{
	Transport:     &http.Transport{IdleConnTimeout: 30 * time.Second, MaxIdleConnsPerHost: 2, MaxResponseHeaderBytes: 32 << 10},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func (s deliverySettings) call(ctx context.Context, method string, args any, out any, allowText bool) error {
	const version = "2026-07-28"
	payload, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{
		"name": method, "arguments": args, "_meta": map[string]any{"io.modelcontextprotocol/protocolVersion": version, "io.modelcontextprotocol/clientCapabilities": map[string]any{}},
	}})
	if err != nil {
		return deliveryUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, "POST", s.GateURL, bytes.NewReader(payload))
	if err != nil {
		return deliveryUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+s.GateToken)
	req.Header.Set("MCP-Protocol-Version", version)
	req.Header.Set("MCP-Method", "tools/call")
	req.Header.Set("MCP-Name", method)
	resp, err := deliveryClient.Do(req)
	if err != nil {
		return deliveryUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return deliveryUnavailable
	}
	media, _, _ := strings.Cut(resp.Header.Get("Content-Type"), ";")
	data, err := deliveryReply(resp.Body, media, allowText)
	if err != nil || json.Unmarshal(data, out) != nil {
		return deliveryUnavailable
	}
	return nil
}

func deliveryReply(body io.Reader, media string, allowText bool) (json.RawMessage, error) {
	const maxBytes = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err != nil || len(raw) > maxBytes {
		return nil, deliveryUnavailable
	}
	var reply struct {
		JSONRPC string
		ID      int
		Error   json.RawMessage
		Result  struct {
			IsError           bool
			StructuredContent json.RawMessage
			Content           []struct{ Type, Text string }
		}
	}
	if media == "text/event-stream" {
		scan := bufio.NewScanner(bytes.NewReader(raw))
		scan.Buffer(nil, maxBytes)
		for scan.Scan() {
			data, ok := strings.CutPrefix(scan.Text(), "data:")
			if !ok {
				continue
			}
			var item struct{ ID int }
			if json.Unmarshal([]byte(data), &item) == nil && item.ID == 1 {
				raw = []byte(data)
				break
			}
		}
	} else if media != "application/json" {
		return nil, deliveryUnavailable
	}
	if json.Unmarshal(raw, &reply) != nil || reply.ID != 1 || reply.JSONRPC != "2.0" || reply.Error != nil || reply.Result.IsError {
		return nil, deliveryUnavailable
	}
	data := reply.Result.StructuredContent
	// Git 服务返回单条 JSON 文本。管理服务必须返回结构化结果，不能从说明文字提取交付事实。
	if allowText && data == nil && len(reply.Result.Content) == 1 && reply.Result.Content[0].Type == "text" {
		data = []byte(reply.Result.Content[0].Text)
	}
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil, deliveryUnavailable
	}
	return data, nil
}

func (s deliverySettings) read(ctx context.Context, tool string, args any, out any) error {
	var instance string
	switch tool {
	case "tfs_get_branch", "tfs_check_commit_work_items":
		instance = "tfs-mcp"
	case "wxp_pr_status", "wxp_build_status":
		instance = "admin-mcp"
	default:
		return forbidden()
	}
	ref := "mcp." + instance + "." + tool
	input := map[string]any{"instance_id": instance, "tool_ref": ref}
	var desc map[string]json.RawMessage
	if err := s.call(ctx, "gate_tool_describe", input, &desc, false); err != nil {
		return err
	}
	var id, name, rev string
	if json.Unmarshal(desc["instance_id"], &id) != nil || id != instance || json.Unmarshal(desc["tool_ref"], &name) != nil || name != ref ||
		json.Unmarshal(desc["schema_revision"], &rev) != nil || !validDocumentRevision(rev) {
		return deliveryUnavailable
	}
	input["schema_revision"] = rev
	input["arguments"] = args
	return s.call(ctx, "gate_tool_invoke", input, out, instance == "tfs-mcp")
}

func (d *deliveryCheck) verify(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	s, q := d.Settings, d.Query
	repo := s.Repositories[q.Repository]
	switch q.Type {
	case "git":
		var ref struct{ Name, ObjectID string }
		if err := s.read(ctx, "tfs_get_branch", map[string]string{"project": repo.Project, "repositoryId": repo.RepositoryID, "branchName": q.Branch}, &ref); err != nil {
			return err
		}
		if ref.Name != q.Branch || !strings.EqualFold(ref.ObjectID, q.CommitID) {
			return deliveryUnconfirmed
		}
		if q.WorkItemID == "" {
			return nil
		}
		var links struct {
			CommitID      string
			HasWorkItems  bool
			WorkItemCount int
			WorkItems     []string
		}
		if err := s.read(ctx, "tfs_check_commit_work_items", map[string]string{"project": repo.Project, "repositoryId": repo.RepositoryID, "commitId": q.CommitID}, &links); err != nil {
			return err
		}
		if !strings.EqualFold(links.CommitID, q.CommitID) || !links.HasWorkItems || links.WorkItemCount != len(links.WorkItems) || !slices.Contains(links.WorkItems, q.WorkItemID) {
			return deliveryUnconfirmed
		}
		return nil
	case "pr":
		var status struct {
			Result struct {
				HTTPStatus                                                                int
				Code, RepositoryID, PRID, SourceCommit, TargetBranch, Status, CurrentStep string
				Merged, CommitMatches, ExpectedChangeMerged, Terminal                     bool
				RequiresReview                                                            *bool
			}
		}
		args := map[string]any{"input": map[string]string{"repositoryId": repo.PRRepositoryID, "prId": q.PRID, "expectedSourceCommit": q.CommitID}}
		if err := s.read(ctx, "wxp_pr_status", args, &status); err != nil {
			return err
		}
		p := status.Result
		if p.HTTPStatus >= 500 || p.HTTPStatus == 403 {
			return deliveryUnavailable
		}
		if p.HTTPStatus != 200 || p.Code != "PR_STATUS_OK" || p.RepositoryID != repo.PRRepositoryID || p.PRID != q.PRID || !strings.EqualFold(p.SourceCommit, q.CommitID) ||
			p.TargetBranch != q.Branch || p.Status != "SUCCESS" || p.CurrentStep != "FINISH" || !p.Merged || !p.Terminal || !p.CommitMatches || !p.ExpectedChangeMerged ||
			p.RequiresReview == nil || *p.RequiresReview {
			return deliveryUnconfirmed
		}
		return nil
	case "build":
		return d.verifyBuild(ctx)
	}
	return deliveryUnconfirmed
}

type deliveryBuildStatus struct {
	HTTPStatus                                  int
	Code, Kind, BatchID, VersionID, IterationID string
	SourcePage, SourcePageSize, MatchedTotal    int
	ApplicationIDs                              []string
	HistoryVerified, SourceComplete             bool
	Batch                                       struct{ Terminal bool }
	View                                        struct {
		Offset, Returned int
		HasMore          *bool
		NextOffset       int
		Continuation     string
	}
	Items []struct {
		ApplicationID, ModuleName, Branch, CommitID string
		Status                                      struct {
			Raw      string
			Terminal bool
			Success  *bool
		}
	}
}

func (d *deliveryCheck) verifyBuild(ctx context.Context) error {
	q := d.Query
	args := map[string]any{"kind": "full", "versionId": q.VersionID, "batchId": q.BatchID, "iterationId": q.IterationID, "sourcePage": q.SourcePage, "sourcePageSize": q.SourcePageSize}
	if len(q.ApplicationIDs) > 0 {
		args["applicationIds"] = q.ApplicationIDs
	}
	// 原批次查询不能再按分支或模块筛选。只在同一行判定目标结果，不将整批或其他模块的成功套过来。
	view := map[string]any{"pageSize": 50}
	args["view"] = view
	offset, matched, total := 0, 0, -1
	for offset < 10000 {
		var resp struct{ Result deliveryBuildStatus }
		if err := d.Settings.read(ctx, "wxp_build_status", map[string]any{"input": args}, &resp); err != nil {
			return err
		}
		b := resp.Result
		if b.HTTPStatus >= 500 || b.HTTPStatus == 403 {
			return deliveryUnavailable
		}
		slices.Sort(b.ApplicationIDs)
		if b.HTTPStatus != 200 || b.Code != "BUILD_STATUS_OK" || b.Kind != "full" || b.BatchID != q.BatchID || b.VersionID != q.VersionID || b.IterationID != q.IterationID ||
			b.SourcePage != q.SourcePage || b.SourcePageSize != q.SourcePageSize || b.ApplicationIDs == nil || !slices.Equal(b.ApplicationIDs, q.ApplicationIDs) ||
			!b.HistoryVerified || !b.SourceComplete || !b.Batch.Terminal || b.View.Offset != offset || b.View.Returned != len(b.Items) || len(b.Items) == 0 ||
			b.View.HasMore == nil || total >= 0 && b.MatchedTotal != total {
			return deliveryUnconfirmed
		}
		total = b.MatchedTotal
		for _, item := range b.Items {
			if item.ModuleName != q.Repository || item.Branch != q.Branch {
				continue
			}
			matched++
			pass := q.Outcome == "success"
			raw := "1"
			if !pass {
				raw = "2"
			}
			if matched > 1 || !strings.EqualFold(item.CommitID, q.CommitID) || len(q.ApplicationIDs) > 0 && !slices.Contains(q.ApplicationIDs, item.ApplicationID) ||
				!item.Status.Terminal || item.Status.Raw != raw || item.Status.Success == nil || *item.Status.Success != pass {
				return deliveryUnconfirmed
			}
		}
		offset += len(b.Items)
		if !*b.View.HasMore {
			if matched == 1 && offset == total {
				return nil
			}
			return deliveryUnconfirmed
		}
		if offset >= total || b.View.NextOffset != offset || b.View.Continuation == "" || len(b.View.Continuation) > 64 {
			return deliveryUnconfirmed
		}
		view["offset"], view["continuation"] = offset, b.View.Continuation
	}
	return deliveryUnconfirmed
}
