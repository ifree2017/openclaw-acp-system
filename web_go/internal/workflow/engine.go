package workflow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type Config struct {
	RootDir     string
	GatewayHost string
}

type Stage struct {
	Name       string
	Prompt     string
	OutputFile string
	DependsOn  []string
}

type Workflow struct {
	config      *Config
	runID       string
	runDir      string
	requirement string
}

func NewWorkflow(cfg *Config, requirement string) *Workflow {
	return &Workflow{
		config:      cfg,
		requirement: requirement,
	}
}

func (w *Workflow) Run() error {
	w.runID = time.Now().Format("20060102-150405")
	w.runDir = filepath.Join(w.config.RootDir, "runs", w.runID)

	if err := os.MkdirAll(w.runDir, 0755); err != nil {
		return fmt.Errorf("failed to create run dir: %w", err)
	}

	if err := w.saveRequirement(); err != nil {
		return err
	}

	stages := w.getStages()

	for _, stage := range stages {
		fmt.Printf("==> Running stage: %s\n", stage.Name)

		prompt, err := w.buildPrompt(stage.Name)
		if err != nil {
			return err
		}

		if err := w.savePrompt(stage.Name, prompt); err != nil {
			return err
		}

		sessionID := fmt.Sprintf("wf-%s-%s", w.runID, stage.Name)

		if err := w.runAgent(sessionID, prompt, stage.Name); err != nil {
			fmt.Printf("Stage failed: %s - %v\n", stage.Name, err)
			return err
		}

		fmt.Printf("Stage completed: %s\n", stage.Name)
	}

	fmt.Println("\nWorkflow completed.")
	fmt.Printf("Run directory: %s\n", w.runDir)

	return nil
}

func (w *Workflow) getStages() []Stage {
	return []Stage{
		{
			Name:       "requirement",
			OutputFile: "requirement.json",
		},
		{
			Name:       "arch",
			OutputFile: "arch.json",
			DependsOn:  []string{"requirement"},
		},
		{
			Name:       "design",
			OutputFile: "design.json",
			DependsOn:  []string{"requirement", "arch"},
		},
		{
			Name:       "coding",
			OutputFile: "coding.json",
			DependsOn:  []string{"requirement", "arch", "design"},
		},
		{
			Name:       "test",
			OutputFile: "test.json",
			DependsOn:  []string{"requirement", "coding"},
		},
		{
			Name:       "release",
			OutputFile: "release.json",
			DependsOn:  []string{"requirement", "arch", "design", "coding", "test"},
		},
	}
}

func (w *Workflow) saveRequirement() error {
	reqFile := filepath.Join(w.runDir, "requirement.md")
	return os.WriteFile(reqFile, []byte(w.requirement), 0644)
}

func (w *Workflow) savePrompt(stageName, prompt string) error {
	promptFile := filepath.Join(w.runDir, fmt.Sprintf("prompt-%s.txt", stageName))
	return os.WriteFile(promptFile, []byte(prompt), 0644)
}

func (w *Workflow) buildPrompt(stageName string) (string, error) {
	readFile := func(filename string) string {
		data, _ := os.ReadFile(filepath.Join(w.runDir, filename))
		return string(data)
	}

	switch stageName {
	case "requirement":
		return w.buildRequirementPrompt(), nil

	case "arch":
		return fmt.Sprintf(`You are the architecture agent.

Requirement:
%s

Task:
1) Propose architecture and module boundaries.
2) Define APIs/contracts.
3) Identify technical risks.
Output markdown with sections: Architecture, APIs, Risks.`, readFile("requirement.md")), nil

	case "design":
		return fmt.Sprintf(`You are the design agent.

Inputs:
- Requirement:
%s
- Architecture:
%s

Task:
1) Produce implementation design.
2) Break into tasks with order and owners.
Output markdown with sections: Design, Task Breakdown, Dependencies.`, readFile("requirement.md"), readFile("arch.md")), nil

	case "coding":
		return fmt.Sprintf(`You are the coding agent.

Inputs:
- Requirement:
%s
- Architecture:
%s
- Design:
%s

Task:
1) Provide concrete implementation plan and patch strategy.
2) Include key files and test updates.
Output markdown with sections: Code Plan, Files, Patch Notes.`, readFile("requirement.md"), readFile("arch.md"), readFile("design.md")), nil

	case "test":
		return fmt.Sprintf(`You are the test agent.

Inputs:
- Requirement:
%s
- Coding Plan:
%s

Task:
1) Create test plan (unit/integration/e2e where relevant).
2) Define pass/fail gates.
Output markdown with sections: Test Plan, Test Cases, Gates.`, readFile("requirement.md"), readFile("coding.md")), nil

	case "release":
		return fmt.Sprintf(`You are the release agent.

Inputs:
- Requirement:
%s
- Architecture:
%s
- Design:
%s
- Coding Plan:
%s
- Test Plan:
%s

Task:
1) Produce release checklist.
2) Draft release notes.
3) List rollback strategy.
Output markdown with sections: Checklist, Release Notes, Rollback.`,
			readFile("requirement.md"),
			readFile("arch.md"),
			readFile("design.md"),
			readFile("coding.md"),
			readFile("test.md")), nil
	}

	return "", fmt.Errorf("unknown stage: %s", stageName)
}

func (w *Workflow) buildRequirementPrompt() string {
	return fmt.Sprintf(`You are the requirement agent.

Requirement:
%s

Task:
1) Rewrite the requirement into a clear implementation backlog.
2) Add acceptance criteria.
3) List assumptions and risks.
Output markdown with sections: Scope, Acceptance Criteria, Risks.`, w.requirement)
}

func (w *Workflow) runAgent(sessionID, prompt, stageName string) error {
	gatewayHost := w.config.GatewayHost
	if gatewayHost == "" {
		gatewayHost = "openclaw-gateway"
	}

	cmd := exec.Command("docker", "exec", gatewayHost, "openclaw", "agent",
		"--session-id", sessionID,
		"--message", prompt,
		"--json")

	outputFile := filepath.Join(w.runDir, stageName+".json")
	out, err := cmd.Output()
	if err != nil {
		errMsg := fmt.Sprintf("command failed: %v", err)
		if len(out) > 0 {
			errMsg += fmt.Sprintf("\nOutput: %s", string(out))
		}
		os.WriteFile(outputFile, []byte(errMsg), 0644)
		return err
	}

	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, out, "", "  "); err == nil {
		os.WriteFile(outputFile, prettyJSON.Bytes(), 0644)
	} else {
		os.WriteFile(outputFile, out, 0644)
	}

	return nil
}

func (w *Workflow) GetRunID() string {
	return w.runID
}

func (w *Workflow) GetRunDir() string {
	return w.runDir
}
