package service

type CodeService struct {
	// executor   pkg.CodeExecutor
	// repository repository.CodeRepository
}

// func (s *CodeService) Execute(req domain.CodeExecutionRequest) (*domain.CodeResult, error) {
// 	// Validate code constraints
// 	if err := validateCode(req.Code, req.Language); err != nil {
// 		return nil, err
// 	}

// 	// Get test cases from database
// 	testCases, err := s.repository.GetTestCases(req.AssignmentID)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// Execute in sandbox
// 	return s.executor.RunTests(req.Code, req.Language, testCases)
// }
