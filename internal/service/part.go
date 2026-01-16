package service

import (
	"Unbewohnte/SkilLab/internal/domain"
	"Unbewohnte/SkilLab/internal/pkg/sandbox"
	"Unbewohnte/SkilLab/internal/repository"
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type QuizResult struct {
	Score     int
	Passed    bool
	Total     int
	Questions []QuizQuestionResult
}

type QuizQuestionResult struct {
	QuestionID    uuid.UUID
	Question      string
	Type          domain.QuestionType
	UserAnswer    string
	Correct       bool
	CorrectAnswer string // For text questions or showing correct option
}

type PartService struct {
	repo           repository.PartRepository
	userRepo       repository.UserRepository
	courseRepo     repository.CourseRepository
	grader         GraderService
	completionRepo repository.CompletionRepository
	mediaRepo      repository.PartMediaRepository
}

func NewPartService(
	repo repository.PartRepository,
	userRepo repository.UserRepository,
	courseRepo repository.CourseRepository,
	grader GraderService,
	completionRepo repository.CompletionRepository,
	mediaRepo repository.PartMediaRepository,
) *PartService {
	return &PartService{
		repo:           repo,
		userRepo:       userRepo,
		courseRepo:     courseRepo,
		grader:         grader,
		completionRepo: completionRepo,
		mediaRepo:      mediaRepo,
	}
}

func (s *PartService) GetPart(ctx context.Context, partID uuid.UUID) (*domain.Part, error) {
	return s.repo.GetByID(ctx, partID)
}

func (s *PartService) GetPartWithTestCases(ctx context.Context, partID uuid.UUID) (*domain.Part, error) {
	return s.repo.GetWithTestCases(ctx, partID)
}

func (s *PartService) DeletePart(ctx context.Context, partID uuid.UUID) error {
	return s.repo.Delete(ctx, partID)
}

func (s *PartService) GetCompletionStats(ctx context.Context, partID uuid.UUID) (*domain.CompletionStats, error) {
	return s.repo.GetCompletionStats(ctx, partID)
}

func (s *PartService) GetRecentCompletions(
	ctx context.Context,
	partID uuid.UUID,
	limit int,
) ([]domain.Completion, error) {
	return s.repo.GetRecentCompletions(ctx, partID, limit)
}

func (s *PartService) SubmitSolution(
	ctx context.Context,
	userID, partID uuid.UUID,
	code, lang string,
) (*domain.GradeResult, error) {
	part, err := s.repo.GetWithTestCasesAndFiles(ctx, partID)
	if err != nil {
		return nil, err
	}

	// Process part files only
	var files []sandbox.ExecutionFile
	for _, f := range part.Files {
		files = append(files, sandbox.ExecutionFile{
			Name:    f.FileName,
			Content: f.Content,
		})
	}

	// Grade the solution
	result, err := s.grader.GradeSolution(ctx, code, lang, part.TestCases, files)
	if err != nil {
		return nil, err
	}

	// Record completion if all tests passed
	if result.Passed {
		// Check if completion already exists
		completion, err := s.completionRepo.GetByUserAndPart(ctx, userID, partID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Error checking completion: %v", err)
		}

		// If no completion exists, create one
		if completion == nil {
			_, err := s.completionRepo.Create(ctx, domain.Completion{
				UserID:      userID,
				PartID:      partID,
				CompletedAt: time.Now(),
			})
			if err != nil {
				log.Printf("Failed to create completion: %v", err)
			}
		}
	}

	return result, nil
}

func (s *PartService) UpdatePart(
	ctx context.Context,
	partID uuid.UUID,
	title string,
	content string,
	partType domain.PartType,
	order int,
	testCases []domain.TestCase,
	questions []domain.QuizQuestion,
) error {
	// Get current part to check its type
	currentPart, err := s.repo.GetByID(ctx, partID)
	if err != nil {
		return err
	}

	// Prepare updates for part metadata
	updates := map[string]interface{}{
		"title":      title,
		"content":    content,
		"type":       partType,
		"order":      order,
		"updated_at": time.Now(),
	}

	// Handle test cases based on type change
	if currentPart.Type == domain.PartTypeCoding && partType != domain.PartTypeCoding {
		// Switching from coding to non-coding: delete all test cases
		if err := s.repo.DeleteAllTestCases(ctx, partID); err != nil {
			return err
		}
	} else if partType == domain.PartTypeCoding {
		// Staying as coding or switching to coding: update test cases
		if err := s.repo.UpdateTestCases(ctx, partID, testCases); err != nil {
			return err
		}
	}

	// Handle quiz questions based on type change
	if currentPart.Type == domain.PartTypeQuiz && partType != domain.PartTypeQuiz {
		// Switching from quiz to non-quiz: delete all quiz questions and their options
		if err := s.repo.DeleteAllQuizQuestions(ctx, partID); err != nil {
			return err
		}
	}

	// Update part metadata (INCLUDING TYPE) before adding quiz questions
	if err := s.repo.UpdatePartial(ctx, partID, updates); err != nil {
		return err
	}

	// Only after updating the part type, handle quiz questions
	if partType == domain.PartTypeQuiz {
		// Delete ALL existing questions first
		if err := s.repo.DeleteAllQuizQuestions(ctx, partID); err != nil {
			return err
		}

		for i := range questions {
			// Reset question ID to create new record
			questions[i].ID = uuid.Nil
			questions[i].PartID = partID

			// Only reset option IDs, NOT QuestionID
			for j := range questions[i].Options {
				questions[i].Options[j].ID = uuid.Nil
			}

			if err := s.CreateQuizQuestion(ctx, partID, questions[i]); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *PartService) GetPartWithTestCasesAndStatus(
	ctx context.Context,
	partID uuid.UUID,
	userID uuid.UUID,
) (*domain.Part, error) {
	part, err := s.repo.GetWithTestCases(ctx, partID)
	if err != nil {
		return nil, err
	}

	// Check if user has completed this part
	completion, err := s.completionRepo.GetByUserAndPart(ctx, userID, partID)
	if err == nil && completion != nil {
		part.IsCompleted = true
	}

	return part, nil
}

func (s *PartService) GetPartsCompletionStatus(
	ctx context.Context,
	userID uuid.UUID,
	partIDs []uuid.UUID,
) (map[uuid.UUID]bool, error) {
	statusMap := make(map[uuid.UUID]bool)

	for _, partID := range partIDs {
		completion, err := s.completionRepo.GetByUserAndPart(ctx, userID, partID)
		statusMap[partID] = err == nil && completion != nil // true if completed, false if not
	}

	return statusMap, nil
}

func (s *PartService) GetWithTestCasesAndFiles(
	ctx context.Context,
	partID uuid.UUID,
) (*domain.Part, error) {
	return s.repo.GetWithTestCasesAndFiles(ctx, partID)
}

func (s *PartService) AddPartFiles(
	ctx context.Context,
	partID uuid.UUID,
	files []domain.PartFile,
) error {
	return s.repo.AddPartFiles(ctx, partID, files)
}

func (s *PartService) DeletePartFile(
	ctx context.Context,
	fileID uuid.UUID,
) error {
	return s.repo.DeletePartFile(ctx, fileID)
}

func (s *PartService) GetPartWithFiles(
	ctx context.Context,
	partID uuid.UUID,
) (*domain.Part, error) {
	return s.repo.GetWithFiles(ctx, partID)
}

func (s *PartService) GetFull(
	ctx context.Context,
	partID uuid.UUID,
	userID uuid.UUID,
) (*domain.Part, error) {
	part, err := s.repo.GetWithTestCasesAndFiles(ctx, partID)
	if err != nil {
		return nil, err
	}

	// Fetch quiz questions if this is a quiz part
	if part.Type == domain.PartTypeQuiz {
		quizQuestions, err := s.GetQuizQuestions(ctx, partID)
		if err != nil {
			log.Printf("Failed to get quiz questions while fetching full part: %v", err)
		} else {
			part.QuizQuestions = quizQuestions
		}
	}

	if userID != uuid.Nil {
		completion, err := s.completionRepo.GetByUserAndPart(ctx, userID, partID)
		if err == nil && completion != nil {
			part.IsCompleted = true
		}
	}

	media, err := s.mediaRepo.GetByPartID(ctx, partID)
	if err != nil {
		return part, nil
	}

	part.Media = media

	return part, nil
}

func (s *PartService) DownloadPartFile(
	ctx context.Context,
	fileID uuid.UUID,
) ([]byte, *domain.PartFile, error) {
	file, err := s.repo.GetPartFile(ctx, fileID)
	if err != nil {
		return nil, nil, err
	}
	return file.Content, file, nil
}

func (s *PartService) AddMedia(ctx context.Context, partID uuid.UUID, fileName string, data []byte, mimeType string) (*domain.PartMedia, error) {
	// Determine media type from mimeType
	var mediaType domain.MediaType
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		mediaType = domain.MediaTypeImage
	case strings.HasPrefix(mimeType, "video/"):
		mediaType = domain.MediaTypeVideo
	case strings.HasPrefix(mimeType, "audio/"):
		mediaType = domain.MediaTypeAudio
	default:
		return nil, errors.New("unsupported media type")
	}

	media := &domain.PartMedia{
		ID:        uuid.New(),
		PartID:    partID,
		FileName:  fileName,
		Data:      data,
		MimeType:  mimeType,
		MediaType: mediaType,
		CreatedAt: time.Now(),
	}

	if err := s.mediaRepo.Create(ctx, media); err != nil {
		return nil, err
	}

	return media, nil
}

func (s *PartService) GetMedia(ctx context.Context, mediaID uuid.UUID) (*domain.PartMedia, error) {
	return s.mediaRepo.GetByID(ctx, mediaID)
}

func (s *PartService) GetPartMedia(ctx context.Context, partID uuid.UUID) ([]domain.PartMedia, error) {
	return s.mediaRepo.GetByPartID(ctx, partID)
}

func (s *PartService) DeleteMedia(ctx context.Context, mediaID uuid.UUID) error {
	return s.mediaRepo.Delete(ctx, mediaID)
}

func (s *PartService) CreateQuizQuestion(ctx context.Context, partID uuid.UUID, question domain.QuizQuestion) error {
	// Verify part exists and is of quiz type
	part, err := s.repo.GetByID(ctx, partID)
	if err != nil {
		return err
	}

	if part.Type != domain.PartTypeQuiz {
		return errors.New("can only add questions to quiz parts")
	}

	question.PartID = partID
	return s.repo.CreateQuizQuestion(ctx, &question)
}

func (s *PartService) UpdateQuizQuestion(ctx context.Context, question domain.QuizQuestion) error {
	return s.repo.UpdateQuizQuestion(ctx, &question)
}

func (s *PartService) DeleteQuizQuestion(ctx context.Context, questionID uuid.UUID) error {
	return s.repo.DeleteQuizQuestion(ctx, questionID)
}

func (s *PartService) GetQuizQuestions(ctx context.Context, partID uuid.UUID) ([]domain.QuizQuestion, error) {
	return s.repo.GetQuizQuestions(ctx, partID)
}

func (s *PartService) SubmitQuiz(
	ctx context.Context,
	userID, partID uuid.UUID,
	answers map[uuid.UUID]string, // questionID -> answer
) (*QuizResult, error) {
	// Get the quiz questions with their options
	questions, err := s.repo.GetQuizQuestions(ctx, partID)
	if err != nil {
		return nil, err
	}

	// Calculate score
	score := 0
	total := len(questions)
	questionResults := make([]QuizQuestionResult, 0, total)

	// Process each question
	for _, q := range questions {
		userAnswer, exists := answers[q.ID]
		if !exists {
			userAnswer = ""
		}

		correct := false
		correctAnswer := ""
		userAnswers := []string{}

		// Parse multiple answers safely using JSON
		if len(q.Options) > 0 {
			// Count correct options
			correctOptions := make([]string, 0)
			for _, opt := range q.Options {
				if opt.IsCorrect {
					correctOptions = append(correctOptions, opt.Text)
				}
			}

			if len(correctOptions) == 1 {
				// Single correct answer question
				for _, opt := range q.Options {
					if opt.Text == userAnswer {
						correct = opt.IsCorrect
						break
					}
				}
				correctAnswer = correctOptions[0]
			} else {
				// Multiple correct answers question
				// Parse JSON array safely
				err := json.Unmarshal([]byte(userAnswer), &userAnswers)
				if err != nil {
					log.Printf("Error parsing multiple answers for question %s: %v", q.ID, err)
					userAnswers = []string{} // Default to empty array
				}

				// Create maps for efficient checking
				userAnswerMap := make(map[string]bool)
				for _, ans := range userAnswers {
					userAnswerMap[ans] = true
				}

				correctOptionMap := make(map[string]bool)
				for _, opt := range correctOptions {
					correctOptionMap[opt] = true
				}

				// Check if all selected answers are correct and all correct answers are selected
				correct = true

				// 1. Check if any selected answer is incorrect
				for ans := range userAnswerMap {
					if !correctOptionMap[ans] {
						correct = false
						break
					}
				}

				// 2. Check if any correct answer is not selected
				if correct {
					for opt := range correctOptionMap {
						if !userAnswerMap[opt] {
							correct = false
							break
						}
					}
				}

				correctAnswer = strings.Join(correctOptions, ", ")
			}
		}

		if correct {
			score++
		}

		// Format user answer for display
		displayAnswer := userAnswer
		if len(userAnswers) > 0 {
			displayAnswer = strings.Join(userAnswers, ", ")
		}

		questionResults = append(questionResults, QuizQuestionResult{
			QuestionID:    q.ID,
			Question:      q.Question,
			Type:          q.Type,
			UserAnswer:    displayAnswer,
			Correct:       correct,
			CorrectAnswer: correctAnswer,
		})
	}

	// Determine if quiz is passed (at least 70% correct)
	passed := score*100/total >= 70

	// Create submission record
	submission := domain.QuizSubmission{
		UserID:    userID,
		PartID:    partID,
		Score:     score,
		Passed:    passed,
		CreatedAt: time.Now(),
	}

	// Create answer records
	answerRecords := make([]domain.QuizAnswer, 0, len(answers))
	for questionID, answer := range answers {
		isCorrect := false

		// Find this question to determine if answer is correct
		for _, qr := range questionResults {
			if qr.QuestionID == questionID && qr.Correct {
				isCorrect = true
				break
			}
		}

		answerRecords = append(answerRecords, domain.QuizAnswer{
			QuestionID: questionID,
			Answer:     answer,
			IsCorrect:  isCorrect,
		})
	}

	// Save submission and answers
	if err := s.repo.CreateQuizSubmission(ctx, &submission, answerRecords); err != nil {
		// Log error but don't fail the submission result
		log.Printf("Failed to save quiz submission: %v", err)
	}

	// Record completion if passed
	if passed {
		// Check if completion already exists
		completion, err := s.completionRepo.GetByUserAndPart(ctx, userID, partID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Error checking completion: %v", err)
		}

		// If no completion exists, create one
		if completion == nil {
			_, err := s.completionRepo.Create(ctx, domain.Completion{
				UserID:      userID,
				PartID:      partID,
				CompletedAt: time.Now(),
			})
			if err != nil {
				log.Printf("Failed to create completion: %v", err)
			}
		}
	}

	return &QuizResult{
		Score:     score,
		Passed:    passed,
		Total:     total,
		Questions: questionResults,
	}, nil
}

func (s *PartService) GetUserQuizSubmissions(ctx context.Context, userID, partID uuid.UUID, limit int) ([]domain.QuizSubmission, error) {
	return s.repo.GetUserQuizSubmissions(ctx, userID, partID, limit)
}

func (s *PartService) GetQuizSubmissionDetails(ctx context.Context, submissionID uuid.UUID) (*domain.QuizSubmission, []domain.QuizAnswer, error) {
	return s.repo.GetQuizSubmissionDetails(ctx, submissionID)
}

func (s *PartService) GetPartsByCourseID(ctx context.Context, courseID uuid.UUID) ([]domain.Part, error) {
	return s.repo.GetPartsByCourseID(ctx, courseID)
}
