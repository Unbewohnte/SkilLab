package grader

type JUnitGrader struct {
	similarityThreshold float64
}

func (g *JUnitGrader) Grade(output string, expected string) (float64, error) {
	// Compare outputs with:
	// - Exact match
	// - Floating point approximations
	// - Set comparisons
	// - Custom evaluation scripts
	return 0.0, nil
}
