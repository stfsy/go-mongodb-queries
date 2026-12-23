package mq

import (
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type sortEntry struct {
	field     string
	direction int32
}

// Sort is a security-hardened builder for MongoDB sort documents.
// It validates every field path against operator injection and strictly emits int32(1) or int32(-1),
// preventing $meta or arbitrary object injection in sort specifications.
//
// Builder methods mutate the receiver in place; do not copy a Sort by value after first use
// (its slice may alias the embedded bootstrap array). A constructed Sort is safe for
// concurrent Build/BuildWithOptions calls, but must not be mutated concurrently.
// Calling Asc or Desc on a nil receiver returns nil and fails closed at Build with ErrEmptySort.
type Sort struct {
	entries   []sortEntry
	bootstrap [2]sortEntry
}

// NewSort creates a new empty Sort builder.
func NewSort() *Sort {
	s := &Sort{}
	s.entries = s.bootstrap[:0]
	return s
}

// Asc appends an ascending sort specification (1) for the given field.
func (s *Sort) Asc(field string) *Sort {
	if s == nil {
		return nil
	}
	if s.entries == nil {
		s.entries = s.bootstrap[:0]
	}
	s.entries = append(s.entries, sortEntry{
		field:     field,
		direction: 1,
	})
	return s
}

// Desc appends a descending sort specification (-1) for the given field.
func (s *Sort) Desc(field string) *Sort {
	if s == nil {
		return nil
	}
	if s.entries == nil {
		s.entries = s.bootstrap[:0]
	}
	s.entries = append(s.entries, sortEntry{
		field:     field,
		direction: -1,
	})
	return s
}

// Build validates all sort field paths using DefaultOptions and compiles the Sort specification
// into an ordered bson.D document.
// Returns ErrEmptySort if no sort fields were added, ErrMaxFieldsExceeded if the field count exceeds
// DefaultMaxFields, ErrInvalidFieldName if any field path is unsafe, or ErrDuplicateSortField if the
// same or a conflicting parent/child field appears more than once.
func (s *Sort) Build() (bson.D, error) {
	return s.BuildWithOptions(DefaultOptions())
}

// BuildWithOptions validates all sort field paths using the provided Options and compiles the Sort
// specification into an ordered bson.D document.
func (s *Sort) BuildWithOptions(opts Options) (bson.D, error) {
	if s == nil || len(s.entries) == 0 {
		return nil, ErrEmptySort
	}

	cfg := opts.normalized()
	entries := s.entries
	n := len(entries)
	if n > cfg.MaxFields {
		return nil, fmt.Errorf("%w: %d exceeds maximum %d", ErrMaxFieldsExceeded, n, cfg.MaxFields)
	}

	doc := make(bson.D, 0, n)
	conflicts := newFieldConflictTracker(n)

	for i := 0; i < n; i++ {
		field := entries[i].field
		err := ValidateField(field)
		if err != nil {
			return nil, err
		}
		if conflictWith, hasConflict := conflicts.add(field); hasConflict {
			return nil, fmt.Errorf("%w: field %q conflicts with %q", ErrDuplicateSortField, field, conflictWith)
		}
		var dirVal any = int32(-1)
		if entries[i].direction == 1 {
			dirVal = int32(1)
		}
		doc = append(doc, bson.E{
			Key:   field,
			Value: dirVal,
		})
	}

	return doc, nil
}

// SortAsc creates a new Sort builder initialized with an ascending sort on field.
func SortAsc(field string) *Sort {
	return NewSort().Asc(field)
}

// SortDesc creates a new Sort builder initialized with a descending sort on field.
func SortDesc(field string) *Sort {
	return NewSort().Desc(field)
}

// SortStage compiles s using DefaultOptions and wraps it in a MongoDB $sort aggregation stage:
// bson.D{{Key: "$sort", Value: sortDoc}}.
func SortStage(s *Sort) (bson.D, error) {
	return SortStageWithOptions(s, DefaultOptions())
}

// SortStageWithOptions compiles s using the provided Options and wraps it in a MongoDB $sort aggregation stage:
// bson.D{{Key: "$sort", Value: sortDoc}}.
func SortStageWithOptions(s *Sort, opts Options) (bson.D, error) {
	doc, err := s.BuildWithOptions(opts)
	if err != nil {
		return nil, err
	}
	return bson.D{{Key: "$sort", Value: doc}}, nil
}
