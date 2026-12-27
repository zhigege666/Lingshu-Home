package home

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// HTTP 用例需要的是可初始化的空库。只缓存当前程序完成迁移后的数据库字节，
// 不启动 App，也不复制用户、会话、密钥或后台任务。迁移专项仍直接从原始库开始。
var sqliteHTTPTemplate = sync.OnceValues(func() ([]byte, error) {
	dir, err := os.MkdirTemp("", "home-empty-schema-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	store, err := openStore(ctx, Config{DataDir: dir, StorageProvider: "sqlite"})
	if err != nil {
		return nil, err
	}
	// 只复制主文件。先确认所有已提交的页写回，再关闭最后一个连接。
	var busy, pages, written int
	err = store.DB.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &pages, &written)
	if err = errors.Join(err, store.Close()); err != nil {
		return nil, err
	}
	if busy != 0 || pages != 0 || written != 0 {
		return nil, errors.New("SQLite test template checkpoint did not finish")
	}
	return os.ReadFile(filepath.Join(dir, "lingshu-home.db"))
})

func openHTTPFixture(t *testing.T, c Config) *App {
	t.Helper()
	if c.StorageProvider == "sqlite" {
		image, err := sqliteHTTPTemplate()
		if err != nil {
			t.Fatal(err)
		}
		// 只允许写入本用例第一次创建的数据目录，已有库不能被覆盖。
		if err := os.Mkdir(c.DataDir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(c.DataDir, "lingshu-home.db"), image, 0600); err != nil {
			t.Fatal(err)
		}
	}
	// 仍按真实启动流程校验迁移版本与校验和，并生成每个实例独立的运行状态。
	app, err := Open(c)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func TestSQLiteHTTPFixtureIsolation(t *testing.T) {
	first := openHTTPFixture(t, coreConfig(t, false))
	defer first.Close()
	if _, err := first.store.DB.Exec("CREATE TABLE fixture_marker (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	second := openHTTPFixture(t, coreConfig(t, false))
	defer second.Close()
	var markers int
	if err := second.store.DB.QueryRow("SELECT count(*) FROM sqlite_master WHERE name = 'fixture_marker'").Scan(&markers); err != nil {
		t.Fatal(err)
	}
	settings, err := second.loadSettings(t.Context(), second.store.DB)
	if err != nil || settings.Initialized || markers != 0 {
		t.Fatalf("HTTP fixture must start uninitialized and isolated: markers=%d, error=%v", markers, err)
	}
}
