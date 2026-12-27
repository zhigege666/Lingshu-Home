package home

import (
	"reflect"
	"strings"
	"testing"
)

func TestProjectMemoryCandidateMigration(t *testing.T) {
	for _, provider := range []string{"sqlite", "postgres"} {
		t.Run(provider, func(t *testing.T) {
			db, store := documentMigrationDB(t, provider == "postgres")
			// 使用带原件索引、发布快照、书签和来源活动的旧库，升级到 023 再引入候选箱。
			seedSessionUpgrade(t, db, store, 9, false, nil)
			dir, err := migrationFiles.ReadDir("migrations/" + provider)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range dir {
				name := entry.Name()
				if name > "009_document_activity.sql" && name <= shortIDMigrationName && strings.HasSuffix(name, ".sql") {
					if err := applyHistoricalWorkMigration(t.Context(), store, name); err != nil {
						t.Fatal(name, err)
					}
				}
			}
			tables := []string{"document_sources", "documents", "document_activity", "document_bookmarks", "document_published_assets", "integration_tokens"}
			before := map[string]componentMigrationRows{}
			for _, table := range tables {
				before[table] = componentCaptureRows(t, db, table, nil)
			}
			exec := func(sql string) {
				t.Helper()
				if _, err := db.Exec(sql); err != nil {
					t.Fatal(err)
				}
			}
			// 在写入迁移回执时失败，确保本次建表与迁移记录一并回滚。
			if provider == "postgres" {
				exec("CREATE FUNCTION fail_inbox_024() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.version='024_project_memory_candidates.sql' THEN RAISE EXCEPTION 'injected inbox failure'; END IF; RETURN NEW; END $$")
				exec("CREATE TRIGGER fail_inbox BEFORE INSERT ON schema_migrations FOR EACH ROW EXECUTE FUNCTION fail_inbox_024()")
			} else {
				exec("CREATE TRIGGER fail_inbox BEFORE INSERT ON schema_migrations WHEN NEW.version='024_project_memory_candidates.sql' BEGIN SELECT RAISE(ABORT,'injected inbox failure'); END")
			}
			if err := store.migrate(t.Context()); err == nil || !strings.Contains(err.Error(), "injected inbox failure") {
				t.Fatalf("未命中预设的 024 迁移失败，%v", err)
			}
			if _, err := db.Exec("SELECT 1 FROM project_memory_candidates"); err == nil {
				t.Fatal("失败回滚后不应残留候选表")
			}
			drop := "DROP TRIGGER fail_inbox"
			if provider == "postgres" {
				drop += " ON schema_migrations"
			}
			exec(drop)
			for range 2 {
				if err := store.migrate(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			var n int
			if err := db.QueryRow("SELECT COUNT(*) FROM project_memory_candidates").Scan(&n); err != nil || n != 0 {
				t.Fatalf("升级后候选表应为空，数量 %d，%v", n, err)
			}
			for table, original := range before {
				if !reflect.DeepEqual(original, componentCaptureRows(t, db, table, nil)) {
					t.Fatalf("升级修改了原表 %s", table)
				}
			}
		})
	}
}
