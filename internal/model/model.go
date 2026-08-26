// Package model defines the semantic data IR: what a data source *means*,
// independent of pixels, renderers, styles, or themes.
package model

import "time"

// Metadata describes the provenance of a semantic dataset.
type Metadata struct {
	Source    string            `yaml:"source,omitempty" json:"source,omitempty"`
	SourceID  string            `yaml:"source_id,omitempty" json:"source_id,omitempty"`
	Title     string            `yaml:"title,omitempty" json:"title,omitempty"`
	Generated time.Time         `yaml:"generated,omitempty" json:"generated,omitempty"`
	Extra     map[string]string `yaml:"extra,omitempty" json:"extra,omitempty"`
}

// EntityID is a stable identifier for an Entity.
type EntityID string

// Entity is a meaningful object in the source (file, directory, commit, branch,
// package, service, author, ...). It carries no coordinate or rendering state.
type Entity struct {
	ID         EntityID
	Kind       string
	Label      string
	Attributes map[string]any
	Metrics    map[string]float64
}

// RelationID is a stable identifier for a Relation.
type RelationID string

// Relation is a meaningful relationship between two entities.
type Relation struct {
	ID         RelationID
	Source     EntityID
	Target     EntityID
	Kind       string
	Weight     float64
	Attributes map[string]any
}

// GroupID is a stable identifier for a Group.
type GroupID string

// Group is a semantic cluster of entities.
type Group struct {
	ID         GroupID
	Label      string
	Members    []EntityID
	Attributes map[string]any
}

// Metric is a numeric observation that a later mapping stage may turn into a
// visual property. It stays independent of any visualization.
type Metric struct {
	Name   string
	Value  float64
	Target EntityID
}

// Sequence is an ordered run of entities (a call, a timeline, a pipeline).
type Sequence struct {
	ID       string
	Entities []EntityID
}

// Data is the root of the semantic model.
type Data struct {
	Metadata  Metadata
	Entities  []Entity
	Relations []Relation
	Groups    []Group
	Sequences []Sequence
	Metrics   []Metric
}

// Entity returns the entity with the given ID and whether it was found.
func (d *Data) Entity(id EntityID) (Entity, bool) {
	for _, e := range d.Entities {
		if e.ID == id {
			return e, true
		}
	}
	return Entity{}, false
}
