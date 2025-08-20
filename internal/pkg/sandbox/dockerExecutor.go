package sandbox

import (
	"Unbewohnte/SkilLab/internal/domain"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/client"
)

const (
	timeoutSeconds = 60
	memoryLimitMB  = 256
)

type ExecutionFile struct {
	Name    string
	Content []byte
}

type DockerExecutor struct {
	client *client.Client
}

func NewDockerExecutor() (*DockerExecutor, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}
	return &DockerExecutor{client: cli}, nil
}

func (e *DockerExecutor) RunTests(
	ctx context.Context,
	code string,
	lang string,
	tests []domain.TestCase,
	files []ExecutionFile,
) ([]domain.TestResult, error) {
	// Create temp directory
	tempDir, err := os.MkdirTemp("", "skillab-sandbox")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// Write part files FIRST
	for _, file := range files {
		filePath := filepath.Join(tempDir, file.Name)

		// Create directory if needed
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory for %s: %w", file.Name, err)
		}

		if err := os.WriteFile(filePath, file.Content, 0644); err != nil {
			return nil, fmt.Errorf("failed to write file %s: %w", file.Name, err)
		}
	}

	// Prepare execution files AFTER part files
	if err := prepareExecutionFiles(tempDir, code, lang, tests); err != nil {
		return nil, err
	}

	// Create container
	containerConfig := &container.Config{
		Image:      getLanguageImage(lang),
		Cmd:        []string{"sh", "/runner/run.sh"},
		WorkingDir: "/workspace",
	}

	hostConfig := &container.HostConfig{
		Mounts: []mount.Mount{
			{
				Type:     mount.TypeBind,
				Source:   tempDir,
				Target:   "/workspace",
				ReadOnly: false,
			},
		},
		Resources: container.Resources{
			Memory:   memoryLimitMB * 1024 * 1024, // MB to bytes
			NanoCPUs: 1e9,                         // 1 CPU core
		},
		AutoRemove:     true,
		NetworkMode:    "none", // Disable networking
		ReadonlyRootfs: false,
	}

	resp, err := e.client.ContainerCreate(ctx, containerConfig, hostConfig, nil, nil, "")
	if err != nil {
		return nil, fmt.Errorf("failed to create container: %w", err)
	}

	// Start container with timeout
	timeoutCtx, cancel := context.WithTimeout(ctx, timeoutSeconds*time.Second)
	defer cancel()

	if err := e.client.ContainerStart(timeoutCtx, resp.ID, container.StartOptions{}); err != nil {
		return nil, fmt.Errorf("failed to start container: %w", err)
	}

	// Wait for container to finish
	statusCh, errCh := e.client.ContainerWait(timeoutCtx, resp.ID, container.WaitConditionNotRunning)
	select {
	case err := <-errCh:
		if err != nil {
			return nil, fmt.Errorf("container wait error: %w", err)
		}
	case <-statusCh:
	}

	// Read results
	resultsFile := filepath.Join(tempDir, "results.json")
	resultsData, err := os.ReadFile(resultsFile)
	if err != nil {
		// Try to get logs if results missing
		logs, _ := e.getContainerLogs(ctx, resp.ID)
		return nil, fmt.Errorf("failed to read results: %w\nLogs: %s", err, logs)
	}

	var testResults []domain.TestResult
	if err := json.Unmarshal(resultsData, &testResults); err != nil {
		return nil, fmt.Errorf("failed to parse results: %w", err)
	}

	return testResults, nil
}

func (e *DockerExecutor) getContainerLogs(ctx context.Context, containerID string) (string, error) {
	reader, err := e.client.ContainerLogs(ctx, containerID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
	})
	if err != nil {
		return "", err
	}
	defer reader.Close()

	logs, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}
	return string(logs), nil
}

// Helper functions
func getLanguageImage(lang string) string {
	switch lang {
	case "python":
		return "skillab-python:latest"
	case "nodejs":
		return "skillab-nodejs:latest"
	case "go":
		return "skillab-golang:latest"
	case "cpp":
		return "skillab-cpp:latest"
	case "java":
		return "skillab-java:latest"
	default:
		return "skillab-generic:latest"
	}
}

func prepareExecutionFiles(dir, code, lang string, tests []domain.TestCase) error {
	// Ensure directory exists
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create execution directory: %w", err)
	}

	// Write code file
	codeFile := filepath.Join(dir, "code."+getFileExtension(lang))
	if err := os.WriteFile(codeFile, []byte(code), 0644); err != nil {
		return err
	}

	// Write tests JSON
	testsFile := filepath.Join(dir, "tests.json")
	testsData, err := json.Marshal(tests)
	if err != nil {
		return err
	}
	if err := os.WriteFile(testsFile, testsData, 0644); err != nil {
		return err
	}

	// Copy runner script (pre-built in Docker image)
	return nil
}

func getFileExtension(lang string) string {
	switch lang {
	case "python":
		return "py"
	case "go":
		return "go"
	case "nodejs":
		return "js"
	case "cpp":
		return "cpp"
	case "java":
		return "java"
	default:
		return "txt"
	}
}
