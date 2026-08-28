package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/cryskram/veyra/internal/extractor"
)

func mkTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	must := func(rel, body string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A deliberately stable tree: files, nested dirs, a VCS dir, a config dir.
	must("main.go", "package main\n")
	must("src/engine.go", "package src\n")
	must("src/util/helper.go", "package util\n")
	must("internal/.git/config", "fake")       // must be skipped
	must("internal/.veyra/themes/x.yaml", "x") // must be skipped
	must("notes.md", "hello world")
	return dir
}

func TestDetect(t *testing.T) {
	e := New()
	src := extractor.Source{Path: mkTree(t)}
	d := e.Detect(context.Background(), src)
	if !d.Detected {
		t.Fatalf("directory should be detected: %+v", d)
	}
	if d2 := e.Detect(context.Background(), extractor.Source{Path: "definitely-missing"}); d2.Detected {
		t.Fatalf("missing path should not be detected")
	}
}

func TestExtract(t *testing.T) {
	dir := mkTree(t)
	data, err := New().Extract(context.Background(), extractor.Source{Path: dir})
	if err != nil {
		t.Fatal(err)
	}

	if data.Metadata.SourceID != "filesystem" {
		t.Fatalf("unexpected source id %q", data.Metadata.SourceID)
	}

	// Entities: root, internal, src, engine.go, util, helper.go, notes.md, main.go.
	// The .git and .veyra trees are skipped entirely; their parent directory
	// (internal) remains a real entity.
	wantEntity := map[string]string{
		".":                  "directory",
		"internal":           "directory",
		"src":                "directory",
		"src/util":           "directory",
		"main.go":            "file",
		"src/engine.go":      "file",
		"src/util/helper.go": "file",
		"notes.md":           "file",
	}
	seen := map[string]bool{}
	for _, e := range data.Entities {
		seen[string(e.ID)] = true
		if wantKind, ok := wantEntity[string(e.ID)]; ok && e.Kind != wantKind {
			t.Fatalf("entity %q: want kind %q got %q", e.ID, wantKind, e.Kind)
		}
	}
	for id := range wantEntity {
		if !seen[id] {
			t.Fatalf("missing entity %q", id)
		}
	}
	if len(data.Entities) != len(wantEntity) {
		t.Fatalf("expected %d entities, got %d", len(wantEntity), len(data.Entities))
	}

	// Attributes and metrics.
	for i := range data.Entities {
		e := &data.Entities[i]
		if e.ID == "src/util" {
			if d, ok := e.Attributes["depth"].(int); !ok || d != 1 {
				t.Fatalf("unexpected depth for src/util: %v", e.Attributes["depth"])
			}
		}
		if e.ID == "main.go" {
			size, ok := e.Metrics["size_bytes"]
			if !ok || size <= 0 {
				t.Fatalf("expected size_bytes on main.go")
			}
			if ext, ok := e.Attributes["ext"].(string); !ok || ext != ".go" {
				t.Fatalf("unexpected ext: %v", e.Attributes["ext"])
			}
		}
	}

	// Root file_count counts every kept file.
	var rootCount float64
	for i := range data.Entities {
		if data.Entities[i].ID == "." {
			rootCount = data.Entities[i].Metrics["file_count"]
		}
	}
	if rootCount != 4 { // main.go, engine.go, helper.go, notes.md
		t.Fatalf("expected root file_count 4, got %v", rootCount)
	}

	// Relations: every non-root entity has a contains edge from its parent.
	if len(data.Relations) != len(wantEntity)-1 {
		t.Fatalf("expected %d relations, got %d", len(wantEntity)-1, len(data.Relations))
	}
	found := false
	for _, r := range data.Relations {
		if r.Kind != "contains" {
			t.Fatalf("unexpected relation kind %q", r.Kind)
		}
		if r.Source == "." && r.Target == "src" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected root -> src contains relation")
	}
}

func TestExtractTruncationKeepsRoot(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	e := New()
	e.MaxEntities = 5
	for i := 0; i < 6; i++ {
		if err := os.WriteFile(filepath.Join(dir, "d", "f"+itoa(i)+".txt"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := e.Extract(context.Background(), extractor.Source{Path: dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Entities) != 5 {
		t.Fatalf("expected 5 entities after cap, got %d", len(data.Entities))
	}
	if data.Entities[0].ID != "." {
		t.Fatalf("root must be kept first")
	}
	if data.Metadata.Extra["truncated"] != "true" {
		t.Fatalf("expected truncated note in metadata")
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
