package home

import (
	"maps"
	"reflect"
	"testing"
)

func TestProjectMemoryHealthPendingRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, trigger string
		previous      int
	}{
		{"首建审批回滚", "status ON project_memory_candidates", 0},
		{"追加索引回滚", "revision ON documents", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newMemoryInbox(t, false)
			if tc.previous != 0 {
				f.save(f.change(""), "")
			}
			doc := f.evidence("design.md", "存储选型：保留 SQLite。")
			in := autoProposal(f, doc)
			db := f.app.store.DB
			if _, err := db.Exec("CREATE TRIGGER fail_memory_health BEFORE UPDATE OF " + tc.trigger + " BEGIN SELECT RAISE(ABORT,'simulated rollback'); END"); err != nil {
				t.Fatal(err)
			}
			f.propose(in, "document_index_pending")
			if _, err := db.Exec("DROP TRIGGER fail_memory_health"); err != nil {
				t.Fatal(err)
			}
			failed := f.propose(in, "")
			requireMemoryResolution(t, failed, "pending", "verification_failed")
			inbox := f.inbox + "/" + failed["id"].(string)
			base := "/spaces/" + f.shared + "/project-memory"
			links := base + "/links?documentId=" + doc["id"].(string)
			rescan := "/spaces/" + f.shared + "/document-sources/" + f.sourceID + "/scan"
			if tc.previous == 0 {
				f.list(f.query(), "project_memory_unindexed")
				f.owner.ok("POST", rescan, map[string]any{})
			}
			// 追加时尚未重扫，仍应以真实原文核对，并保留之前的正式决定。
			current := f.list(f.query(), "")
			if current["total"] != float64(tc.previous) || len(current["entries"].([]any)) != tc.previous ||
				integrationObject(t, current["counts"])["fact"] != float64(0) || current["checks"] != nil {
				t.Fatalf("未补记内容进入默认检索，正式条目应有 %d 条，实际 %v", tc.previous, current["total"])
			}
			query := f.query()
			query["includeReview"] = true
			review := f.list(query, "")
			row := integrationObject(t, review["entries"].([]any)[0])
			id := row["id"].(string)
			if review["total"] != float64(tc.previous+1) || row["evidenceDocumentId"] != doc["id"] {
				t.Fatal("人工核对无法定位已落盘的待补记条目")
			}
			detail := f.owner.ok("GET", "/spaces/"+f.shared+"/documents/"+current["documentId"].(string), nil)
			for _, view := range []map[string]any{review, integrationObject(t, detail["projectMemory"])} {
				check := integrationObject(t, integrationObject(t, view["checks"])[id])
				if !reflect.DeepEqual(check, map[string]any{"issues": []any{"pending_recovery"}}) {
					t.Fatalf("待补记应单独标识，不得作为已核实的关联返回，%v", check)
				}
			}
			if tc.previous != 0 {
				f.owner.ok("POST", rescan, map[string]any{})
			}
			center := f.owner.ok("GET", base+"?reviewOnly=true", nil)
			if center["total"] != float64(1) || center["pendingCount"] != float64(1) {
				t.Fatalf("目录没有提示待补记的项目，%v", center)
			}
			summary := integrationObject(t, center["items"].([]any)[0])
			if summary["activeCount"] != float64(tc.previous) || summary["reviewCount"] != float64(1) || summary["retiredCount"] != float64(0) {
				t.Fatalf("待补记须独立于正式有效数，%v", summary)
			}
			if got := f.owner.ok("GET", links, nil); got["total"] != float64(0) {
				t.Fatal("待补记项被当作正式回链")
			}
			// 即使直接保存提交完全相同内容，也不能替代确认箱的补记事务。
			direct := f.change(current["revision"])
			direct["entry"] = row
			f.save(direct, "project_memory_recovery_required")
			changed := maps.Clone(row)
			changed["title"] = "绕过恢复"
			direct["entry"] = changed
			if err := statusWant(t, f.owner, 409, "POST", base, direct); err["code"] != "project_memory_recovery_required" {
				t.Fatalf("普通编辑错误码不正确，%v", err)
			}
			f.save(f.change(current["revision"]), "project_memory_recovery_required")
			another := f.propose(f.proposal(newProjectMemoryEntryID()), "")
			otherPath := f.inbox + "/" + another["id"].(string)
			if err := statusWant(t, f.owner, 409, "POST", otherPath+"/review", memoryAcceptanceFor(f.owner.ok("GET", otherPath, nil))); err["code"] != "project_memory_recovery_required" {
				t.Fatalf("其他候选绕过原件恢复，%v", err)
			}
			// 相同 UUID 在同源另一个项目不属于这条候选。
			other := f.change("")
			other["projectId"] = "beta"
			other["entry"].(map[string]any)["id"] = id
			f.save(other, "")
			checkOther := f.query()
			checkOther["projectId"] = "beta"
			if got := f.list(checkOther, ""); got["total"] != float64(1) {
				t.Fatal("错误冻结了其他项目")
			}
			preview := f.owner.ok("GET", inbox, nil)
			body := memoryAcceptanceFor(preview)
			body["entry"] = preview["recoveryEntry"]
			done := f.owner.ok("POST", inbox+"/review", body)
			if done["entryId"] != id || done["revision"] != current["revision"] || done["status"] != "accepted" {
				t.Fatal("原候选没有原样完成补记")
			}
			if got := f.list(f.query(), ""); got["total"] != float64(tc.previous+1) || integrationObject(t, got["counts"])["fact"] != float64(1) {
				t.Fatal("补记成功后没有自动恢复正式检索和计数")
			}
			if got := f.owner.ok("GET", links, nil); got["total"] != float64(1) {
				t.Fatal("补记后没有恢复正式回链")
			}
			if got := f.owner.ok("GET", base+"?reviewOnly=true", nil); got["total"] != float64(0) {
				t.Fatal("补记后仍有待复核项目")
			}
			f.save(f.change(done["revision"]), "")
		})
	}
}

func TestProjectMemoryHealthPendingConflicts(t *testing.T) {
	formal := projectMemoryEntry{ID: memoryFirstID, Title: "项目事项", Kind: "fact", Content: "已确认的内容", State: "active", Source: "例会"}
	pending := projectMemoryEntry{ID: memorySecondID, Title: "项目事项", Kind: "decision", Content: "尚未完成确认", State: "active", Source: "待核对", ReviewOn: "2020-01-01"}
	entries := []projectMemoryEntry{formal, pending}
	checks := projectMemoryChecks(entries, nil, map[string]bool{pending.ID: true}, "2027-01-01")
	if len(checks) != 1 || !reflect.DeepEqual(checks[pending.ID].Issues, []string{"pending_recovery"}) {
		t.Fatalf("待补记记录不应影响已确认的同名条目，得到 %v", checks)
	}
	after := projectMemoryChecks(entries, nil, nil, "2027-01-01")
	if !reflect.DeepEqual(after[formal.ID].Issues, []string{"conflict"}) || !reflect.DeepEqual(after[pending.ID].Issues, []string{"expired", "conflict"}) {
		t.Fatalf("完成补记后应恢复正常的到期和冲突判断，得到 %v", after)
	}
}

func TestProjectMemoryHealthReservedID(t *testing.T) {
	f := newMemoryInbox(t, false)
	c := f.propose(f.proposal(memoryFirstID), "")
	var reserved string
	if err := f.app.store.DB.QueryRowContext(t.Context(), f.app.store.Query("SELECT entry_id FROM project_memory_candidates WHERE id=? AND status='pending'"), c["id"]).Scan(&reserved); err != nil {
		t.Fatal(err)
	}
	write := f.change("")
	write["entry"].(map[string]any)["id"] = reserved
	f.save(write, "project_memory_recovery_required")
	// 没有真正落盘的普通待审核建议，不能让同项目其他 UUID 的首次保存也失效。
	first := f.save(f.change(""), "")
	write["expectedRevision"] = first["revision"]
	f.save(write, "project_memory_recovery_required")
	if got := f.list(f.query(), ""); got["total"] != float64(1) || got["revision"] != first["revision"] {
		t.Fatal("待审核建议预留的 UUID 被普通保存认领")
	}
}
