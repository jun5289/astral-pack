package patch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Event is a progress notification for the UI.
type Event struct {
	Type      string `json:"type"` // status | progress | done | error | notice
	Message   string `json:"message"`
	Done      int64  `json:"done"`
	Total     int64  `json:"total"`
	FileIndex int    `json:"fileIndex"`
	FileCount int    `json:"fileCount"`
}

// Reporter receives progress events. It may be nil.
type Reporter func(Event)

func (r Reporter) emit(e Event) {
	if r != nil {
		r(e)
	}
}

// SyncResult summarises one synchronisation.
type SyncResult struct {
	Downloaded []string
	Skipped    []string
	MovedAway  []string // unlisted files moved to the backup folder
	BackupDir  string
}

// Syncer makes the game folder match a manifest.
type Syncer struct {
	Client      *http.Client
	InstanceDir string
	Report      Reporter
	Now         func() time.Time
	// Side is "client" or "server"; files for the other side are skipped
	// and, inside managed folders, moved away like unlisted files.
	Side string
	// Keep lists extra relative paths inside managed folders that must not
	// be moved away (e.g. a server's own server-only mods).
	Keep []string
}

// Sync downloads changed files (verified by SHA-256) and moves files that are
// no longer listed out of the managed folders into .launcher-backup. Nothing
// is ever deleted outright.
func (s *Syncer) Sync(ctx context.Context, m *Manifest) (*SyncResult, error) {
	if s.Client == nil {
		s.Client = http.DefaultClient
	}
	if s.Now == nil {
		s.Now = time.Now
	}
	if err := os.MkdirAll(s.InstanceDir, 0o755); err != nil {
		return nil, fmt.Errorf("게임 폴더를 만들 수 없습니다: %w", err)
	}
	res := &SyncResult{}

	type job struct {
		entry FileEntry
		dest  string
	}
	var jobs []job
	var total int64
	files := s.filesForSide(m)
	for i, f := range files {
		s.Report.emit(Event{Type: "status", Message: "파일 확인 중: " + f.Path, FileIndex: i + 1, FileCount: len(files)})
		dest := filepath.Join(s.InstanceDir, filepath.FromSlash(f.Path))
		need, err := needsDownload(dest, f)
		if err != nil {
			return nil, err
		}
		if !need {
			res.Skipped = append(res.Skipped, f.Path)
			continue
		}
		jobs = append(jobs, job{f, dest})
		total += f.Size
	}

	var done int64
	for i, j := range jobs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		s.Report.emit(Event{Type: "progress", Message: "다운로드: " + j.entry.Path, Done: done, Total: total, FileIndex: i + 1, FileCount: len(jobs)})
		n, err := s.download(ctx, j.entry, j.dest, func(cur int64) {
			s.Report.emit(Event{Type: "progress", Message: "다운로드: " + j.entry.Path, Done: done + cur, Total: total, FileIndex: i + 1, FileCount: len(jobs)})
		})
		if err != nil {
			return nil, err
		}
		done += n
		res.Downloaded = append(res.Downloaded, j.entry.Path)
	}

	if err := s.cleanManaged(m, files, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (s *Syncer) filesForSide(m *Manifest) []FileEntry {
	var out []FileEntry
	for _, f := range m.Files {
		if f.ForSide(s.Side) {
			out = append(out, f)
		}
	}
	return out
}

func needsDownload(dest string, f FileEntry) (bool, error) {
	st, err := os.Stat(dest)
	if errors.Is(err, fs.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("%s 확인 실패: %w", f.Path, err)
	}
	if st.IsDir() {
		return false, fmt.Errorf("%s 위치에 같은 이름의 폴더가 있습니다", f.Path)
	}
	if !f.AlwaysOverwrite() {
		return false, nil // player-editable file that already exists
	}
	sum, err := FileSHA256(dest)
	if err != nil {
		return false, fmt.Errorf("%s 확인 실패: %w", f.Path, err)
	}
	return sum != f.SHA256, nil
}

// FileSHA256 returns the lowercase hex SHA-256 of a file.
func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

type progressWriter struct {
	n  int64
	cb func(int64)
	t  time.Time
}

func (p *progressWriter) Write(b []byte) (int, error) {
	p.n += int64(len(b))
	if p.cb != nil && time.Since(p.t) > 100*time.Millisecond {
		p.t = time.Now()
		p.cb(p.n)
	}
	return len(b), nil
}

func (s *Syncer) download(ctx context.Context, f FileEntry, dest string, cb func(int64)) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return 0, err
	}
	resp, err := s.Client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("%s 다운로드 실패 (인터넷 연결 확인): %w", f.Path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("%s 다운로드 실패: HTTP %d", f.Path, resp.StatusCode)
	}

	tmp := dest + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return 0, fmt.Errorf("%s 저장 실패: %w", f.Path, err)
	}
	h := sha256.New()
	pw := &progressWriter{cb: cb}
	n, copyErr := io.Copy(io.MultiWriter(out, h, pw), resp.Body)
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil {
		os.Remove(tmp)
		return 0, fmt.Errorf("%s 다운로드 중 끊김: %v", f.Path, errors.Join(copyErr, closeErr))
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != f.SHA256 {
		os.Remove(tmp)
		return 0, fmt.Errorf("%s 파일 검증 실패 (업로드 직후라면 몇 분 뒤 다시 시도하세요)", f.Path)
	}
	if err := os.Rename(tmp, dest); err != nil {
		os.Remove(tmp)
		return 0, fmt.Errorf("%s 교체 실패 — 마인크래프트가 실행 중이면 종료 후 다시 시도하세요: %w", f.Path, err)
	}
	return n, nil
}

// cleanManaged moves files inside managed folders that the manifest no longer
// lists into .launcher-backup/<timestamp>/, keeping their relative path.
func (s *Syncer) cleanManaged(m *Manifest, files []FileEntry, res *SyncResult) error {
	listed := map[string]bool{}
	for _, f := range files {
		listed[strings.ToLower(f.Path)] = true
	}
	for _, k := range s.Keep {
		listed[strings.ToLower(k)] = true
	}
	stamp := s.Now().Format("20060102-150405")
	backupRoot := filepath.Join(s.InstanceDir, ".launcher-backup", stamp)

	for _, dir := range m.ManagedDirs {
		root := filepath.Join(s.InstanceDir, filepath.FromSlash(dir))
		if _, err := os.Stat(root); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		var stray []string
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(s.InstanceDir, p)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if strings.HasSuffix(rel, ".part") || !listed[strings.ToLower(rel)] {
				stray = append(stray, rel)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("%s 폴더 정리 실패: %w", dir, err)
		}
		for _, rel := range stray {
			src := filepath.Join(s.InstanceDir, filepath.FromSlash(rel))
			dst := filepath.Join(backupRoot, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			if err := os.Rename(src, dst); err != nil {
				return fmt.Errorf("%s 정리 실패 — 마인크래프트를 종료 후 다시 시도하세요: %w", rel, err)
			}
			res.MovedAway = append(res.MovedAway, rel)
			res.BackupDir = backupRoot
		}
	}
	return nil
}
