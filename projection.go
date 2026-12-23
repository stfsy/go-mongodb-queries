package mq

import (
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type projectionEntry struct {
	field   string
	include bool
}

// Projection is a security-hardened builder for MongoDB projection documents.
// It validates every field path against operator injection and strictly emits int32(1) or int32(0),
// preventing arbitrary expression or operator injection in projection specifications.
// Positional projection operators (such as "seats.$") are intentionally rejected.
// Note: Build errors may quote conflicting field names; avoid returning raw errors to untrusted clients
// if internal schema field names are sensitive.
type Projection struct {
	entries   []projectionEntry
	bootstrap [6]projectionEntry
}

// NewProjection creates a new empty Projection builder.
func NewProjection() *Projection {
	p := &Projection{}
	p.entries = p.bootstrap[:0]
	return p
}

// Include appends one or more included fields (1) to the projection.
func (p *Projection) Include(fields ...string) *Projection {
	return p.appendFields(fields, true)
}

// Exclude appends one or more excluded fields (0) to the projection.
func (p *Projection) Exclude(fields ...string) *Projection {
	return p.appendFields(fields, false)
}

func (p *Projection) appendFields(fields []string, include bool) *Projection {
	if p == nil {
		return nil
	}
	if p.entries == nil {
		p.entries = p.bootstrap[:0]
	}
	for _, field := range fields {
		p.entries = append(p.entries, projectionEntry{
			field:   field,
			include: include,
		})
	}
	return p
}

// Build validates all projection field paths and compiles the Projection specification into an ordered bson.D document.
// Returns ErrEmptyProjection if no fields were added, ErrInvalidFieldName if any field path is unsafe,
// ErrDuplicateProjectionField if the same or a conflicting parent/child path appears more than once,
// or ErrMixedProjection if inclusion and exclusion are mixed (except excluding "_id" in an inclusion projection).
func (p *Projection) Build() (bson.D, error) {
	if p == nil || len(p.entries) == 0 {
		return nil, ErrEmptyProjection
	}

	entries := p.entries
	n := len(entries)
	doc := make(bson.D, 0, n)

	hasInclude := false
	hasExcludeNonID := false

	for i := 0; i < n; i++ {
		field := entries[i].field
		err := ValidateField(field)
		if err != nil {
			return nil, err
		}
		for j := 0; j < i; j++ {
			if fieldsConflict(entries[j].field, field) {
				return nil, fmt.Errorf("%w: field %q conflicts with %q", ErrDuplicateProjectionField, field, entries[j].field)
			}
		}

		if entries[i].include {
			hasInclude = true
		} else if field != "_id" {
			hasExcludeNonID = true
		}
		if hasInclude && hasExcludeNonID {
			return nil, ErrMixedProjection
		}

		var flag any = int32(0)
		if entries[i].include {
			flag = int32(1)
		}
		doc = append(doc, bson.E{
			Key:   field,
			Value: flag,
		})
	}

	return doc, nil
}

// Include creates a new Projection builder initialized with the given included fields (1).
func Include(fields ...string) *Projection {
	return NewProjection().Include(fields...)
}

// Exclude creates a new Projection builder initialized with the given excluded fields (0).
func Exclude(fields ...string) *Projection {
	return NewProjection().Exclude(fields...)
}
