package domain

// StudentRepository is a secondary port for storing Student aggregates outside the domain.
type StudentRepository interface {
	NextID() StudentID
	Save(student *Student)
	FindByID(id StudentID) (*Student, bool)
	FindAll() []*Student
	Delete(id StudentID)
}

// RubricRepository is a secondary port for storing the course's Rubric aggregate outside the domain.
type RubricRepository interface {
	Get() *Rubric
	Save(rubric *Rubric)
}

// EvaluationRepository is a secondary port for storing Evaluation aggregates outside the domain.
type EvaluationRepository interface {
	NextID() EvaluationID
	Save(evaluation *Evaluation)
	FindByID(id EvaluationID) (*Evaluation, bool)
	FindByStudent(studentID StudentID) []*Evaluation
	FindAll() []*Evaluation
	Delete(id EvaluationID)
}
