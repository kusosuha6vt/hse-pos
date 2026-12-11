package domain

import "strings"

// Student is an entity and aggregate root representing an evaluated student.
type Student struct {
	id       StudentID
	fullName string
	group    string
}

// NewStudent constructs a validated Student entity.
func NewStudent(id StudentID, fullName, group string) (*Student, error) {
	if !id.Valid() {
		return nil, NewDomainError("student id must be positive")
	}
	trimmedName := strings.TrimSpace(fullName)
	if trimmedName == "" {
		return nil, NewDomainError("student name is required")
	}
	trimmedGroup := strings.TrimSpace(group)
	if trimmedGroup == "" {
		return nil, NewDomainError("student group is required")
	}
	return &Student{
		id:       id,
		fullName: trimmedName,
		group:    trimmedGroup,
	}, nil
}

// ID returns the student's unique identifier.
func (s *Student) ID() StudentID {
	return s.id
}

// FullName returns the student's full name.
func (s *Student) FullName() string {
	return s.fullName
}

// Group returns the student's academic group.
func (s *Student) Group() string {
	return s.group
}

// SameIdentity reports whether two Student entities share the same identifier.
func (s *Student) SameIdentity(other *Student) bool {
	return s != nil && other != nil && s.id == other.id
}

// Clone returns an independent copy of the student entity.
func (s *Student) Clone() *Student {
	if s == nil {
		return nil
	}
	copied := *s
	return &copied
}
