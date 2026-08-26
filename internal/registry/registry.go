// Package registry provides a small, deterministic-by-construction registry
// used by every extension domain (extractors, layouts, styles, renderers,
// themes). Registration is a one-time wiring step intended to happen before
// any concurrent consumer exists; a duplicate ID is a wiring bug and errors.
package registry

import (
	"fmt"
	"sort"
)

// Item is anything addressable by a stable ID (the extension domains satisfy
// this via their ID() method).
type Item interface {
	ID() string
}

// Registry stores items keyed by their stable ID and exposes them in
// deterministic order.
type Registry[T Item] struct {
	byID  map[string]T
	order []string
}

// New returns an empty registry.
func New[T Item]() *Registry[T] {
	return &Registry[T]{byID: make(map[string]T)}
}

// Register adds an item. It returns an error if an item with the same ID is
// already registered, so collisions fail fast instead of being silently
// overwritten.
func (r *Registry[T]) Register(v T) error {
	id := v.ID()
	if _, exists := r.byID[id]; exists {
		return fmt.Errorf("registry: duplicate ID %q", id)
	}
	r.byID[id] = v
	r.order = append(r.order, id)
	return nil
}

// Get returns the item with the given ID and whether it exists.
func (r *Registry[T]) Get(id string) (T, bool) {
	v, ok := r.byID[id]
	return v, ok
}

// List returns registered items sorted by ID for deterministic iteration.
func (r *Registry[T]) List() []T {
	ids := make([]string, len(r.order))
	copy(ids, r.order)
	sort.Strings(ids)

	out := make([]T, 0, len(ids))
	for _, id := range ids {
		out = append(out, r.byID[id])
	}
	return out
}

// Len returns the number of registered items.
func (r *Registry[T]) Len() int { return len(r.order) }
