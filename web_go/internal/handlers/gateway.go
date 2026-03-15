package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"openclaw-web/internal/db"
	"openclaw-web/internal/gitea"
	"openclaw-web/internal/proxy"
	"openclaw-web/internal/workflow"
)

type GatewayHandler struct {
	proxy         *proxy.GatewayProxy
	rootDir       string
	giteaURL      string
	giteaUser     string
	giteaPassword string
	giteaClient   *gitea.Client
}

func NewGatewayHandler(p *proxy.GatewayProxy, rootDir, giteaURL, giteaUser, giteaPassword string, giteaClient *gitea.Client) *GatewayHandler {
	return &GatewayHandler{
		proxy:         p,
		rootDir:       rootDir,
		giteaURL:      giteaURL,
		giteaUser:     giteaUser,
		giteaPassword: giteaPassword,
		giteaClient:   giteaClient,
	}
}

func (h *GatewayHandler) Health(c *gin.Context) {
	healthy := false
	network := "none"

	conn, err := net.DialTimeout("tcp", "openclaw-gateway:18789", 2*time.Second)
	if err == nil {
		conn.Close()
		healthy = true
		network = "docker"
	}

	if !healthy {
		conn, err := net.DialTimeout("tcp", "localhost:18789", 2*time.Second)
		if err == nil {
			conn.Close()
			healthy = true
			network = "host"
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"healthy":     healthy,
		"gateway_url": h.proxy.GetWSEndpoint(),
		"ws_url":      h.proxy.GetWSEndpoint(),
		"network":     network,
	})
}

func (h *GatewayHandler) Sessions(c *gin.Context) {
	result, err := h.proxy.InvokeTool("sessions_list", "json", map[string]interface{}{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *GatewayHandler) Session(c *gin.Context) {
	sessionID := c.Param("session_id")
	result, err := h.proxy.InvokeTool("sessions_history", "json", map[string]interface{}{
		"sessionId": sessionID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *GatewayHandler) Tasks(c *gin.Context) {
	if c.Request.Method == "GET" {
		result, err := h.proxy.InvokeTool("cron_list", "json", map[string]interface{}{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	} else {
		var data map[string]interface{}
		if err := c.ShouldBindJSON(&data); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		message, _ := data["message"].(string)
		if message == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "message is required"})
			return
		}

		result, err := h.proxy.InvokeTool("cron_add", "json", map[string]interface{}{
			"name":    data["name"],
			"cron":    data["cron"],
			"message": message,
			"session": data["session"],
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

func (h *GatewayHandler) Workflow(c *gin.Context) {
	if c.Request.Method == "GET" {
		result, err := h.proxy.InvokeTool("cron_list", "json", map[string]interface{}{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	} else {
		var data map[string]interface{}
		if err := c.ShouldBindJSON(&data); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		requirement, _ := data["requirement"].(string)
		if requirement == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "requirement is required"})
			return
		}

		go h.runWorkflow(requirement)

		c.JSON(http.StatusOK, gin.H{
			"run_id":  generateRunID(),
			"status":  "started",
			"message": "Workflow started successfully",
		})
	}
}

func (h *GatewayHandler) runWorkflow(requirement string) {
	runID := time.Now().Format("20060102-150405")

	if err := db.CreateWorkflow(&db.Workflow{
		ID:          runID,
		Requirement: requirement,
		Status:      "running",
	}); err != nil {
		fmt.Printf("Failed to create workflow in DB: %v\n", err)
	}

	repoURL, err := h.giteaClient.InitRepo(runID, requirement)
	if err != nil {
		fmt.Printf("Failed to create Gitea repo: %v\n", err)
	} else {
		db.UpdateWorkflowGiteaRepo(runID, repoURL)
		fmt.Printf("Created Gitea repo: %s\n", repoURL)
	}

	cfg := &workflow.Config{
		RootDir:     h.rootDir,
		GatewayHost: "openclaw-gateway",
	}

	wf := workflow.NewWorkflow(cfg, requirement, runID, h.giteaClient, repoURL)
	if err := wf.Run(); err != nil {
		fmt.Printf("Workflow error: %v\n", err)
		db.UpdateWorkflowStatus(runID, "failed")
	} else {
		db.UpdateWorkflowStatus(runID, "completed")
	}
}

func (h *GatewayHandler) WorkflowStatus(c *gin.Context) {
	runID := c.Param("run_id")

	result, err := h.proxy.InvokeTool("cron_status", "json", map[string]interface{}{
		"jobId": runID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *GatewayHandler) Agents(c *gin.Context) {
	result, err := h.proxy.InvokeTool("agents_list", "json", map[string]interface{}{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

type WorkflowRun struct {
	ID        string  `json:"id"`
	Status    string  `json:"status"`
	Stages    []Stage `json:"stages"`
	StartedAt string  `json:"started_at"`
}

type Stage struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Content string `json:"content,omitempty"`
}

func (h *GatewayHandler) DeleteWorkflow(c *gin.Context) {
	runID := c.Param("run_id")
	runsDir := filepath.Join(h.rootDir, "runs")
	runPath := filepath.Join(runsDir, runID)

	if _, err := os.Stat(runPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow not found"})
		return
	}

	if err := os.RemoveAll(runPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Workflow deleted", "id": runID})
}

func (h *GatewayHandler) WorkflowRuns(c *gin.Context) {
	runsDir := filepath.Join(h.rootDir, "runs")

	entries, err := os.ReadDir(runsDir)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"workflows": []WorkflowRun{}})
		return
	}

	var runs []WorkflowRun
	stages := []string{"requirement", "arch", "design", "coding", "test", "release"}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		runPath := filepath.Join(runsDir, entry.Name())
		workflow := WorkflowRun{
			ID:        entry.Name(),
			StartedAt: entry.Name(),
			Stages:    []Stage{},
		}

		completed := 0
		for i, stage := range stages {
			stageFile := filepath.Join(runPath, stage+".json")
			if _, err := os.Stat(stageFile); err == nil {
				content, _ := os.ReadFile(stageFile)
				var data map[string]interface{}
				json.Unmarshal(content, &data)

				status := "pending"
				text := ""

				if result, ok := data["result"].(map[string]interface{}); ok {
					if payloads, ok := result["payloads"].([]interface{}); ok && len(payloads) > 0 {
						if p, ok := payloads[0].(map[string]interface{}); ok {
							if t, ok := p["text"].(string); ok {
								text = t
								if !strings.Contains(t, "404") && !strings.Contains(t, "error") {
									status = "completed"
									completed++
								} else {
									status = "failed"
								}
							}
						}
					}
				}

				workflow.Stages = append(workflow.Stages, Stage{
					Name:    stage,
					Status:  status,
					Content: text,
				})
			} else if i <= completed {
				workflow.Stages = append(workflow.Stages, Stage{
					Name:   stage,
					Status: "running",
				})
			}
		}

		if completed == len(stages) {
			workflow.Status = "completed"
		} else if completed > 0 {
			workflow.Status = "running"
		} else {
			workflow.Status = "pending"
		}

		runs = append(runs, workflow)
	}

	sort.Slice(runs, func(i, j int) bool {
		return runs[i].ID > runs[j].ID
	})

	c.JSON(http.StatusOK, gin.H{"workflows": runs})
}

func (h *GatewayHandler) WorkflowRunDetail(c *gin.Context) {
	runID := c.Param("run_id")
	runsDir := filepath.Join(h.rootDir, "runs")
	runPath := filepath.Join(runsDir, runID)

	if _, err := os.Stat(runPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow not found"})
		return
	}

	// Read original requirement
	requirement := ""
	if data, err := os.ReadFile(filepath.Join(runPath, "requirement.md")); err == nil {
		requirement = string(data)
	}

	stages := []string{"requirement", "arch", "design", "coding", "test", "release"}
	var stageList []Stage
	completed := 0

	for _, stage := range stages {
		stageFile := filepath.Join(runPath, stage+".json")
		if _, err := os.Stat(stageFile); err == nil {
			content, _ := os.ReadFile(stageFile)
			var data map[string]interface{}
			json.Unmarshal(content, &data)

			status := "pending"
			text := ""

			if result, ok := data["result"].(map[string]interface{}); ok {
				if payloads, ok := result["payloads"].([]interface{}); ok && len(payloads) > 0 {
					if p, ok := payloads[0].(map[string]interface{}); ok {
						if t, ok := p["text"].(string); ok {
							text = t
							if !strings.Contains(t, "404") && !strings.Contains(t, "error") {
								status = "completed"
								completed++
							} else {
								status = "failed"
							}
						}
					}
				}
			}

			stageList = append(stageList, Stage{
				Name:    stage,
				Status:  status,
				Content: text,
			})
		}
	}

	workflowStatus := "pending"
	if completed == len(stages) {
		workflowStatus = "completed"
	} else if completed > 0 {
		workflowStatus = "running"
	}

	c.JSON(http.StatusOK, gin.H{
		"id":          runID,
		"requirement": requirement,
		"status":      workflowStatus,
		"stages":      stageList,
	})
}

func (h *GatewayHandler) RetryStage(c *gin.Context) {
	runID := c.Param("run_id")
	stage := c.Param("stage")

	runsDir := filepath.Join(h.rootDir, "runs")
	runPath := filepath.Join(runsDir, runID)

	if _, err := os.Stat(runPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow not found"})
		return
	}

	validStages := []string{"requirement", "arch", "design", "coding", "test", "release"}
	valid := false
	for _, s := range validStages {
		if s == stage {
			valid = true
			break
		}
	}
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid stage"})
		return
	}

	promptFile := filepath.Join(runPath, "prompt-"+stage+".txt")

	var prompt string
	if data, err := os.ReadFile(promptFile); err == nil {
		prompt = string(data)
	}

	sessionID := "wf-" + runID + "-" + stage
	go func() {
		h.runStage(sessionID, prompt, stage, runPath)
	}()

	c.JSON(http.StatusOK, gin.H{
		"message": "Stage " + stage + " retry started",
		"stage":   stage,
		"session": sessionID,
	})
}

func (h *GatewayHandler) runStage(sessionID, prompt, stage, runPath string) {
	// Read requirement content
	readFile := func(path string) string {
		if data, err := os.ReadFile(path); err == nil {
			return string(data)
		}
		return ""
	}

	// Replace placeholders in prompt with actual content
	prompt = strings.ReplaceAll(prompt, "$(cat \"${REQ_FILE}\")", readFile(filepath.Join(runPath, "requirement.md")))
	prompt = strings.ReplaceAll(prompt, "$(read_or_empty \"${ARCH_FILE}\")", readFile(filepath.Join(runPath, "arch.md")))
	prompt = strings.ReplaceAll(prompt, "$(read_or_empty \"${DESIGN_FILE}\")", readFile(filepath.Join(runPath, "design.md")))
	prompt = strings.ReplaceAll(prompt, "$(read_or_empty \"${CODING_FILE}\")", readFile(filepath.Join(runPath, "coding.md")))
	prompt = strings.ReplaceAll(prompt, "$(read_or_empty \"${TEST_FILE}\")", readFile(filepath.Join(runPath, "test.md")))

	cmd := exec.Command("docker", "exec", "openclaw-gateway", "openclaw", "agent",
		"--session-id", sessionID,
		"--message", prompt,
		"--json")

	outputFile := filepath.Join(runPath, stage+".json")
	out, _ := cmd.Output()
	os.WriteFile(outputFile, out, 0644)
}

func (h *GatewayHandler) GiteaRepos(c *gin.Context) {
	url := h.giteaURL + "/api/v1/user/repos"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	req.SetBasicAuth(h.giteaUser, h.giteaPassword)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func (h *GatewayHandler) GiteaReleases(c *gin.Context) {
	owner := c.Param("owner")
	repo := c.Param("repo")

	url := h.giteaURL + "/api/v1/repos/" + owner + "/" + repo + "/releases"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	req.SetBasicAuth(h.giteaUser, h.giteaPassword)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", body)
}

func (h *GatewayHandler) GiteaDownload(c *gin.Context) {
	owner := c.Param("owner")
	repo := c.Param("repo")
	fmt := c.Param("fmt")

	cloneURL := h.giteaURL + "/" + owner + "/" + repo + ".git"
	tmpDir, err := os.MkdirTemp("", "git-clone-*")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer os.RemoveAll(tmpDir)

	cmd := exec.Command("git", "clone", "--depth", "1", cloneURL, tmpDir)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	output, err := cmd.CombinedOutput()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": string(output)})
		return
	}

	archivePath := "/tmp/" + repo + "." + fmt
	if fmt == "zip" {
		cmd = exec.Command("zip", "-r", "-q", archivePath, ".")
	} else {
		cmd = exec.Command("tar", "czf", archivePath, "-C", tmpDir, ".")
	}
	cmd.Dir = tmpDir
	cmd.Run()

	c.File(archivePath)
}

func generateRunID() string {
	return "wf-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdef0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[i%len(letters)]
	}
	return string(b)
}

func (h *GatewayHandler) AgentCapabilities(c *gin.Context) {
	caps, err := db.GetAllAgentCapabilities()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"capabilities": caps})
}

func (h *GatewayHandler) AgentCapability(c *gin.Context) {
	agentID := c.Param("agent_id")

	if c.Request.Method == "GET" {
		cap, err := db.GetAgentCapability(agentID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "capability not found"})
			return
		}
		c.JSON(http.StatusOK, cap)
		return
	}

	if c.Request.Method == "DELETE" {
		if err := db.DeleteAgentCapability(agentID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "capability deleted"})
		return
	}

	var req struct {
		SessionName  string `json:"session_name"`
		Capabilities string `json:"capabilities"`
		Description  string `json:"description"`
		Enabled      bool   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cap := &db.AgentCapability{
		AgentID:      agentID,
		SessionName:  req.SessionName,
		Capabilities: req.Capabilities,
		Description:  req.Description,
		Enabled:      req.Enabled,
	}

	if err := db.CreateOrUpdateAgentCapability(cap); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "capability saved", "agent_id": agentID})
}
