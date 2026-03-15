package gitea

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Client struct {
	BaseURL  string
	Username string
	Password string
	Token    string
}

type Repo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Private     bool   `json:"private"`
	AutoInit    bool   `json:"auto_init"`
}

type CreateFileRequest struct {
	Content string `json:"content"`
	Message string `json:"message"`
	Branch  string `json:"branch"`
}

func NewClient(baseURL, username, password string) *Client {
	return &Client{
		BaseURL:  strings.TrimRight(baseURL, "/"),
		Username: username,
		Password: password,
	}
}

func (c *Client) CreateRepo(name, description string) (string, error) {
	repo := Repo{
		Name:        name,
		Description: description,
		Private:     false,
		AutoInit:    true,
	}

	jsonData, err := json.Marshal(repo)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", c.BaseURL+"/api/v1/user/repos", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.SetBasicAuth(c.Username, c.Password)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		return "", fmt.Errorf("failed to create repo: %s", string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if cloneURL, ok := result["clone_url"].(string); ok {
		return cloneURL, nil
	}

	return c.BaseURL + "/" + c.Username + "/" + name + ".git", nil
}

func (c *Client) RepoExists(name string) (bool, error) {
	req, err := http.NewRequest("GET", c.BaseURL+"/api/v1/repos/"+c.Username+"/"+name, nil)
	if err != nil {
		return false, err
	}

	req.SetBasicAuth(c.Username, c.Password)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == 200, nil
}

func (c *Client) CommitFile(repoPath, branch, filePath, content, message string) error {
	tmpDir, err := os.MkdirTemp("", "gitea-commit-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	repoName := filepath.Base(repoPath)
	cloneURL := c.BaseURL + "/" + c.Username + "/" + repoName + ".git"

	cmd := exec.Command("git", "clone", "--bare", cloneURL, tmpDir)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	cmd.Env = append(cmd.Env, "GIT_AUTHOR_NAME=OpenClaw")
	cmd.Env = append(cmd.Env, "GIT_AUTHOR_EMAIL=openclaw@localhost")
	cmd.Env = append(cmd.Env, "GIT_COMMITTER_NAME=OpenClaw")
	cmd.Env = append(cmd.Env, "GIT_COMMITTER_EMAIL=openclaw@localhost")

	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to clone: %s", output)
	}

	workTree := tmpDir + "-work"
	if err := os.MkdirAll(workTree, 0755); err != nil {
		return err
	}

	cmd = exec.Command("git", "worktree", "add", workTree, branch)
	cmd.Dir = tmpDir
	cmd.CombinedOutput()

	fileDir := filepath.Dir(workTree + "/" + filePath)
	if err := os.MkdirAll(fileDir, 0755); err != nil {
		return err
	}

	if err := os.WriteFile(workTree+"/"+filePath, []byte(content), 0644); err != nil {
		return err
	}

	cmd = exec.Command("git", "add", ".")
	cmd.Dir = workTree

	cmd = exec.Command("git", "commit", "-m", message)
	cmd.Dir = workTree
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=OpenClaw")
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_EMAIL=openclaw@localhost")
	cmd.Env = append(os.Environ(), "GIT_COMMITTER_NAME=OpenClaw")
	cmd.Env = append(os.Environ(), "GIT_COMMITTER_EMAIL=openclaw@localhost")

	if output, err := cmd.CombinedOutput(); err != nil {
		if !strings.Contains(string(output), "nothing to commit") {
			return fmt.Errorf("failed to commit: %s", output)
		}
	}

	cmd = exec.Command("git", "push", "origin", branch)
	cmd.Dir = workTree
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")

	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to push: %s", output)
	}

	return nil
}

func (c *Client) InitRepo(workflowID, requirement string) (string, error) {
	repoName := "wf-" + workflowID

	exists, err := c.RepoExists(repoName)
	if err != nil {
		return "", err
	}

	if exists {
		return c.BaseURL + "/" + c.Username + "/" + repoName + ".git", nil
	}

	return c.CreateRepo(repoName, requirement)
}
