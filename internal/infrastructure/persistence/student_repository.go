package persistence

import "pos/internal/domain"

// InMemoryStudentRepository is a secondary adapter implementing domain.StudentRepository in memory.
type InMemoryStudentRepository struct {
	order    []domain.StudentID
	students map[domain.StudentID]*domain.Student
	lastID   domain.StudentID
}

// NewInMemoryStudentRepository creates an empty in-memory student repository.
func NewInMemoryStudentRepository() *InMemoryStudentRepository {
	return &InMemoryStudentRepository{
		students: make(map[domain.StudentID]*domain.Student),
	}
}

// NextID generates the next sequential StudentID.
func (r *InMemoryStudentRepository) NextID() domain.StudentID {
	r.lastID++
	return r.lastID
}

// Save stores a copy of the student, preserving insertion order.
func (r *InMemoryStudentRepository) Save(student *domain.Student) {
	if student == nil {
		return
	}
	if _, exists := r.students[student.ID()]; !exists {
		r.order = append(r.order, student.ID())
	}
	r.students[student.ID()] = student.Clone()
}

// FindByID returns a copy of the student with the given ID, if present.
func (r *InMemoryStudentRepository) FindByID(id domain.StudentID) (*domain.Student, bool) {
	student, ok := r.students[id]
	if !ok {
		return nil, false
	}
	return student.Clone(), true
}

// FindAll returns copies of all stored students in insertion order.
func (r *InMemoryStudentRepository) FindAll() []*domain.Student {
	result := make([]*domain.Student, 0, len(r.order))
	for _, id := range r.order {
		if student, ok := r.students[id]; ok {
			result = append(result, student.Clone())
		}
	}
	return result
}

// Delete removes a student by ID if present.
func (r *InMemoryStudentRepository) Delete(id domain.StudentID) {
	if _, exists := r.students[id]; !exists {
		return
	}
	delete(r.students, id)
	for i, existingID := range r.order {
		if existingID == id {
			r.order = append(r.order[:i], r.order[i+1:]...)
			break
		}
	}
}
