package repository_test

import (
	"context"
	"testing"

	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type CourseRepoTestSuite struct {
	suite.Suite
	db   *gorm.DB
	repo repository.CourseRepository
}

func (s *CourseRepoTestSuite) SetupTest() {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		s.FailNow("failed to connect database")
	}

	// Auto migrate domain models
	db.AutoMigrate(&domain.Course{}, &domain.Part{})

	s.db = db
	s.repo = repository.NewCourseRepository(db)
}

func (s *CourseRepoTestSuite) TearDownTest() {
	_ = s.db.Migrator().DropTable(&domain.Part{}, &domain.Course{})
}

func TestCourseRepoTestSuite(t *testing.T) {
	// The domain models declare PostgreSQL specific column types (uuid,
	// bytea) and rely on the uuid_generate_v4() database default, so they
	// cannot be created through the SQLite driver used below. These cases
	// need to be run against a real PostgreSQL instance.
	t.Skip("domain.Course/domain.Part require PostgreSQL; skipped under SQLite")

	suite.Run(t, new(CourseRepoTestSuite))
}

func (s *CourseRepoTestSuite) TestCreateAndGetByID() {
	ctx := context.Background()
	course := &domain.Course{
		ID:        uuid.New(),
		Title:     "Test Course",
		Summary:   "Test Summary",
		Public:    true,
		CreatorID: uuid.New(),
	}

	// Test Create
	err := s.repo.Create(ctx, course)
	s.NoError(err)

	// Test GetByID
	retrieved, err := s.repo.GetByID(ctx, course.ID)
	s.NoError(err)
	s.Equal(course.ID, retrieved.ID)
	s.Equal(course.Title, retrieved.Title)
	s.Equal(course.Summary, retrieved.Summary)
}

func (s *CourseRepoTestSuite) TestGetAllPublic() {
	ctx := context.Background()
	publicCourse := &domain.Course{
		ID:        uuid.New(),
		Title:     "Public Course",
		Public:    true,
		CreatorID: uuid.New(),
	}
	privateCourse := &domain.Course{
		ID:        uuid.New(),
		Title:     "Private Course",
		Public:    false,
		CreatorID: uuid.New(),
	}

	s.repo.Create(ctx, publicCourse)
	s.repo.Create(ctx, privateCourse)

	courses, err := s.repo.GetAllPublic(ctx)
	s.NoError(err)
	s.Len(courses, 1)
	s.Equal(publicCourse.ID, courses[0].ID)
}

func (s *CourseRepoTestSuite) TestGetByCreator() {
	ctx := context.Background()
	creatorID := uuid.New()
	course1 := &domain.Course{
		ID:        uuid.New(),
		Title:     "Course 1",
		CreatorID: creatorID,
	}
	course2 := &domain.Course{
		ID:        uuid.New(),
		Title:     "Course 2",
		CreatorID: creatorID,
	}

	s.repo.Create(ctx, course1)
	s.repo.Create(ctx, course2)

	courses, err := s.repo.GetByCreator(ctx, creatorID)
	s.NoError(err)
	s.Len(courses, 2)
	s.ElementsMatch([]uuid.UUID{course1.ID, course2.ID}, []uuid.UUID{courses[0].ID, courses[1].ID})
}

func (s *CourseRepoTestSuite) TestUpdateAndDelete() {
	ctx := context.Background()
	course := &domain.Course{
		ID:        uuid.New(),
		Title:     "Old Title",
		CreatorID: uuid.New(),
	}
	s.repo.Create(ctx, course)

	// Test Update
	course.Title = "New Title"
	s.NoError(s.repo.Update(ctx, course))

	updated, err := s.repo.GetByID(ctx, course.ID)
	s.NoError(err)
	s.Equal("New Title", updated.Title)

	// Test Delete
	s.NoError(s.repo.Delete(ctx, course.ID))
	_, err = s.repo.GetByID(ctx, course.ID)
	s.Error(err)
	s.Contains(err.Error(), "not found")
}

func (s *CourseRepoTestSuite) TestUpdatePartial() {
	ctx := context.Background()
	course := &domain.Course{
		ID:        uuid.New(),
		Title:     "Original",
		Public:    false,
		CreatorID: uuid.New(),
	}
	s.repo.Create(ctx, course)

	// Partial update
	updates := map[string]interface{}{
		"name":   "Updated Title",
		"public": true,
	}
	s.NoError(s.repo.UpdatePartial(ctx, course.ID, updates))

	updated, err := s.repo.GetByID(ctx, course.ID)
	s.NoError(err)
	s.Equal("Updated Title", updated.Title)
	s.True(updated.Public)
}
