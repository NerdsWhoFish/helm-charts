package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

func TestPublishRetriesAgainstLatestGitHead(t *testing.T) {
	actionPath := filepath.Join("..", "..", "publish", "action.yml")
	raw, err := os.ReadFile(actionPath)
	if err != nil {
		t.Fatal(err)
	}
	var action struct {
		Runs struct {
			Steps []struct {
				Name string
				Run  string
			}
		}
	}
	if err := yaml.Unmarshal(raw, &action); err != nil {
		t.Fatal(err)
	}
	var script string
	for _, step := range action.Runs.Steps {
		if step.Name == "Import and publish" {
			script = step.Run
			break
		}
	}
	if script == "" {
		t.Fatal("missing Import and publish step")
	}

	upstream := t.TempDir()
	git := initGitFixture(t, upstream)
	// Seed the local remote with the real importer and publisher configuration.
	if err := os.MkdirAll(filepath.Join(upstream, "cmd", "charts"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"go.mod", "go.sum", "cmd/charts/main.go", "publishers.json"} {
		data, err := os.ReadFile(filepath.Join("..", "..", file))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(upstream, file), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	git("add", ".")
	git("commit", "-m", "seed publisher")
	remote := filepath.Join(t.TempDir(), "origin.git")
	git("clone", "--bare", upstream, remote)
	publisher := filepath.Join(t.TempDir(), "publisher")
	git("clone", remote, publisher)

	// Advance the remote after checkout so the first push is rejected.
	otherChart := archiveFixture(t, "fjord-1.1.0.tgz", []fixtureEntry{
		{name: "fjord/Chart.yaml", body: strings.Replace(chart, "1.0.0", "1.1.0", 1)},
	}, time.Time{})
	packages := filepath.Join(upstream, "packages", "fjord")
	if err := os.MkdirAll(packages, 0755); err != nil {
		t.Fatal(err)
	}
	otherBytes, err := os.ReadFile(otherChart)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packages, filepath.Base(otherChart)), otherBytes, 0644); err != nil {
		t.Fatal(err)
	}
	git("add", "packages")
	git("commit", "-m", "publish competing version")
	competing := git("rev-parse", "HEAD")
	git("push", remote, "main")

	archive := archiveFixture(t, "fjord-1.0.0.tgz", []fixtureEntry{{name: "fjord/Chart.yaml", body: chart}}, time.Time{})
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = publisher
	cmd.Env = append(os.Environ(),
		"GOWORK=off", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
		"ARCHIVE="+archive, "SOURCE_REPOSITORY=NerdsWhoFish/fjord", "TARGET_BRANCH=main",
		"RUNNER_TEMP="+t.TempDir(),
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("publish from stale checkout: %v\n%s", err, out)
	}
	git("fetch", remote, "main")
	if parent := git("rev-parse", "FETCH_HEAD^"); parent != competing {
		t.Fatalf("published parent = %s, want competing commit %s", parent, competing)
	}
	if files := git("diff", "--name-only", "FETCH_HEAD^", "FETCH_HEAD"); files != "packages/fjord/fjord-1.0.0.tgz" {
		t.Fatalf("publication changed %q, want only the new chart archive", files)
	}
	if got, want := git("rev-parse", "FETCH_HEAD:packages/fjord/fjord-1.0.0.tgz"), git("hash-object", archive); got != want {
		t.Fatalf("published archive hash = %s, want %s", got, want)
	}
}
