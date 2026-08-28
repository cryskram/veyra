// Package filesystem implements the filesystem extractor. It produces a
// semantic graph of directories and files with "contains" relations. It knows
// nothing about pixels, styles, themes, or rendering.
package filesystem

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cryskram/veyra/internal/extractor"
	"github.com/cryskram/veyra/internal/model"
)

// DefaultMaxEntities is the deterministic soft cap on extracted entities so
// very large repositories stay bounded. The root is always kept.
const DefaultMaxEntities = 5000

// skippedDirNames are walked-but-skipped directory bases at any depth.
var skippedDirNames = map[string]bool{
	".git":         true,
	".hg":          true,
	".svn":         true,
	".veyra":       true,
	"node_modules": true,
}

// Extractor extracts a filesystem tree as semantic data.
type Extractor struct {
	MaxEntities int
}

// New returns a filesystem extractor with the default entity cap.
func New() *Extractor { return &Extractor{MaxEntities: DefaultMaxEntities} }

// ID and Name identify the extractor.
func (e *Extractor) ID() string   { return "filesystem" }
func (e *Extractor) Name() string { return "Filesystem" }

// Detect reports that any directory can be visualized as a filesystem graph.
func (e *Extractor) Detect(_ context.Context, source extractor.Source) extractor.Detection {
	st, err := os.Stat(source.Path)
	if err == nil && st.IsDir() {
		return extractor.Detection{Detected: true, Priority: 1, Reason: "directory"}
	}
	return extractor.Detection{Detected: false, Reason: "not a directory"}
}

// Extract walks the source directory and builds the semantic graph.
func (e *Extractor) Extract(ctx context.Context, source extractor.Source) (*model.Data, error) {
	max := e.MaxEntities
	if max <= 0 {
		max = DefaultMaxEntities
	}

	abs, err := filepath.Abs(source.Path)
	if err != nil {
		return nil, err
	}
	root := filepath.Clean(abs)

	data := &model.Data{
		Metadata: model.Metadata{
			Source:   abs,
			SourceID: "filesystem",
			Title:    filepath.Base(root),
		},
	}

	// Collect every entity first (deterministic DFS with lexical order).
	visited := make(map[string]bool)
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, werr error) error {
		if werr != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir // unreadable directory: skip it deterministically
			}
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		rel = filepath.ToSlash(rel)

		if d.IsDir() {
			name := d.Name()
			if rel != "." && skippedDirNames[name] {
				return fs.SkipDir
			}
			id := "."
			if rel != "." {
				id = rel
			}
			if visited[id] {
				return nil
			}
			visited[id] = true
			data.Entities = append(data.Entities, model.Entity{
				ID:    model.EntityID(id),
				Kind:  "directory",
				Label: name,
				Attributes: map[string]any{
					"name":  name,
					"depth": strings.Count(id, "/"),
				},
				Metrics: map[string]float64{"file_count": 0},
			})
			return nil
		}

		// Symlinks are skipped (never followed; deterministic).
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}

		id := rel
		if id == "" {
			return nil
		}
		if visited[id] {
			return nil
		}
		visited[id] = true
		info, ierr := d.Info()
		if ierr != nil {
			return nil
		}
		ext := filepath.Ext(d.Name())
		data.Entities = append(data.Entities, model.Entity{
			ID:    model.EntityID(id),
			Kind:  "file",
			Label: d.Name(),
			Attributes: map[string]any{
				"name":  d.Name(),
				"ext":   ext,
				"depth": strings.Count(id, "/"),
			},
			Metrics: map[string]float64{"size_bytes": float64(info.Size())},
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Deterministic truncation when over the cap: keep the root plus the
	// lexicographically-first entities by ID.
	if len(data.Entities) > max {
		keep := []model.Entity{data.Entities[0]} // root "."
		rest := data.Entities[1:]
		sort.Slice(rest, func(i, j int) bool { return rest[i].ID < rest[j].ID })
		data.Entities = append(keep, rest[:max-1]...)
		data.Metadata.Extra = map[string]string{"truncated": "true"}
	}
	index := make(map[model.EntityID]bool, len(data.Entities))
	for i := range data.Entities {
		index[data.Entities[i].ID] = true
	}

	// Relations: each entity is contained by its parent directory.
	for i := range data.Entities {
		eid := data.Entities[i].ID
		if eid == "." {
			markRootCounts(&data.Entities, index)
			continue
		}
		parent := parentID(eid)
		if parent == "" || !index[parent] {
			continue
		}
		data.Relations = append(data.Relations, model.Relation{
			ID:     model.RelationID(string(parent) + ">" + string(eid)),
			Source: parent,
			Target: eid,
			Kind:   "contains",
			Weight: 1,
		})
	}
	return data, nil
}

// markRootCounts computes subtree file counts: every kept file increments each
// ancestor directory (including the root).
func markRootCounts(entities *[]model.Entity, index map[model.EntityID]bool) {
	counts := make(map[model.EntityID]float64)
	for i := range *entities {
		e := &(*entities)[i]
		if e.Kind != "file" {
			continue
		}
		p := parentID(e.ID)
		for p != "" {
			if index[p] {
				counts[p]++
			}
			np := parentID(p)
			if np == p {
				break
			}
			p = np
		}
	}
	for i := range *entities {
		e := &(*entities)[i]
		if e.Kind == "directory" {
			if c, ok := counts[e.ID]; ok {
				e.Metrics["file_count"] = c
			}
		}
	}
}

// parentID returns the slash-path directory ID containing id, or "." for the root.
func parentID(id model.EntityID) model.EntityID {
	idx := strings.LastIndex(string(id), "/")
	if idx < 0 {
		return "."
	}
	return id[:idx]
}
