package setting

import (
	"context"
	"database/sql"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/hris-majalengka/api/internal/config"
	"github.com/hris-majalengka/api/internal/httpx"
)

// startedAt diset saat paket dimuat, yaitu saat proses server mulai. Dipakai
// halaman instalasi untuk menunjukkan sudah berapa lama proses ini hidup.
var startedAt = time.Now()

// getInstance menjawab pertanyaan "instalasi ini apa": cabang mana, versi
// aplikasi apa, database mana, folder mana. Semua diturunkan dari konfigurasi
// proses dan query ringan — tidak ada tabel baru yang harus dirawat.
func (h *handler) getInstance(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := time.Now().In(h.deps.Cfg.Location())

	httpx.Data(w, httpx.H{
		"instance": h.instanceIdentity(ctx),
		"app":      h.appIdentity(now),
		"database": h.databaseIdentity(ctx),
		"storage":  inspectDir(config.Abs(h.deps.Cfg.StorageDir), 2000),
		"web":      h.webIdentity(),
	})
}

// instanceIdentity menyusun kunci instalasi. Dua instalasi dengan kode cabang
// sama tetap berbeda bila host atau nama database berbeda.
func instanceKey(cfg config.Config) string {
	parsed, err := url.Parse(cfg.DSN)
	if err == nil && (parsed.Scheme == "postgres" || parsed.Scheme == "postgresql") && parsed.Host != "" {
		return cfg.BranchID + "@" + parsed.Host + "/" + strings.TrimPrefix(parsed.Path, "/")
	}
	return cfg.BranchID
}

func (h *handler) instanceIdentity(ctx context.Context) httpx.H {
	cfg := h.deps.Cfg
	key := instanceKey(cfg)

	data := httpx.H{
		"key":             key,
		"branch_id_env":   cfg.BranchID,
		"app_timezone":    cfg.Timezone,
		"company_name":    nil,
		"branch_code":     nil,
		"branch_name":     nil,
		"branch_timezone": nil,
		"branch_match":    false,
		"logo_url":        "",
	}
	branch, err := h.readBranch(ctx)
	if err != nil {
		return data
	}
	data["company_name"] = nullString(branch.CompanyName)
	data["branch_code"] = branch.Code
	data["branch_name"] = branch.Name
	data["branch_timezone"] = branch.Timezone
	data["branch_match"] = branch.Code == cfg.BranchID
	data["logo_url"] = storedURL(branch.LogoPath.String)
	return data
}

func (h *handler) appIdentity(now time.Time) httpx.H {
	version, revision, modified := buildInfo()
	cfg := h.deps.Cfg

	return httpx.H{
		"version":           version,
		"revision":          revision,
		"modified":          modified,
		"go_version":        runtime.Version(),
		"platform":          runtime.GOOS + "/" + runtime.GOARCH,
		"env":               cfg.Env,
		"port":              cfg.Port,
		"started_at":        startedAt.In(cfg.Location()).Format("2006-01-02 15:04:05"),
		"uptime_seconds":    int64(time.Since(startedAt).Seconds()),
		"server_time":       now.Format("2006-01-02 15:04:05"),
		"session_ttl_hours": int(cfg.SessionTTL.Hours()),
	}
}

// buildInfo membaca versi dari metadata build. Di mesin tanpa riwayat VCS
// (atau build tanpa -buildvcs) hasilnya "dev" — itu jawaban yang jujur.
func buildInfo() (version, revision string, modified bool) {
	version = "dev"
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return version, "", false
	}
	for _, item := range info.Settings {
		switch item.Key {
		case "vcs.revision":
			revision = item.Value
		case "vcs.modified":
			modified = item.Value == "true"
		}
	}
	if revision != "" {
		short := revision
		if len(short) > 12 {
			short = short[:12]
		}
		version = short
		if modified {
			version += "-dirty"
		}
		return version, revision, modified
	}
	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		version = info.Main.Version
	}
	return version, "", false
}

func (h *handler) databaseIdentity(ctx context.Context) httpx.H {
	data := httpx.H{
		"name":              "",
		"server":            "",
		"tables":            0,
		"migrations":        0,
		"latest_migration":  nil,
		"recent_migrations": []httpx.H{},
	}

	var name, server string
	if err := h.deps.DB.QueryRowContext(ctx, `SELECT current_database(), version()`).Scan(&name, &server); err != nil {
		return data
	}
	data["name"] = name
	data["server"] = server

	var tables int
	if err := h.deps.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = current_schema()`).Scan(&tables); err == nil {
		data["tables"] = tables
	}

	var migrations int
	if err := h.deps.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&migrations); err == nil {
		data["migrations"] = migrations
	}

	rows, err := h.deps.DB.QueryContext(ctx, `SELECT version, applied_at FROM schema_migrations
		ORDER BY applied_at DESC, version DESC LIMIT 6`)
	if err != nil {
		return data
	}
	defer rows.Close()

	location := h.deps.Cfg.Location()
	recent := make([]httpx.H, 0, 6)
	for rows.Next() {
		var version string
		var appliedAt sql.NullTime
		if err := rows.Scan(&version, &appliedAt); err != nil {
			continue
		}
		entry := httpx.H{"version": version, "applied_at": nil}
		if appliedAt.Valid {
			entry["applied_at"] = appliedAt.Time.In(location).Format("2006-01-02 15:04")
		}
		recent = append(recent, entry)
	}
	data["recent_migrations"] = recent
	if len(recent) > 0 {
		data["latest_migration"] = recent[0]
	}
	return data
}

// inspectDir adalah ringkasan satu folder: ada/tidak, bisa ditulis/tidak, dan
// berapa berkas. `limit` menjaga folder besar (mis. storage bertahun-tahun)
// tidak membuat halaman instalasi lambat.
func inspectDir(dir string, limit int) httpx.H {
	view := httpx.H{
		"path":      dir,
		"exists":    false,
		"writable":  false,
		"files":     0,
		"bytes":     int64(0),
		"truncated": false,
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return view
	}
	files, bytes, truncated := countFiles(dir, limit)
	view["exists"] = true
	view["writable"] = writable(dir)
	view["files"] = files
	view["bytes"] = bytes
	view["truncated"] = truncated
	return view
}

// writable mencoba menulis berkas kecil lalu menghapusnya. Ini satu-satunya
// cara jujur memastikan folder dapat dipakai proses server.
func writable(dir string) bool {
	file, err := os.CreateTemp(dir, ".tulis-*")
	if err != nil {
		return false
	}
	name := file.Name()
	_ = file.Close()
	_ = os.Remove(name)
	return true
}

func countFiles(dir string, limit int) (files int, bytes int64, truncated bool) {
	_ = filepath.WalkDir(dir, func(_ string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		if files >= limit {
			truncated = true
			return filepath.SkipAll
		}
		files++
		if info, err := entry.Info(); err == nil {
			bytes += info.Size()
		}
		return nil
	})
	return files, bytes, truncated
}

// webIdentity menunjukkan frontend mana yang sedang disajikan SPA.
func (h *handler) webIdentity() httpx.H {
	dir := config.Abs(h.deps.Cfg.WebDir)
	view := httpx.H{
		"dir":            dir,
		"exists":         false,
		"index_built_at": nil,
		"assets":         0,
	}
	if info, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
		view["exists"] = true
		view["index_built_at"] = info.ModTime().In(h.deps.Cfg.Location()).Format("2006-01-02 15:04")
	}
	assets, _, _ := countFiles(filepath.Join(dir, "assets"), 2000)
	view["assets"] = assets
	return view
}
