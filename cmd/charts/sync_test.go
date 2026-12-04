package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncUploadsIndexLastAndRejectsChangedObjects(t *testing.T) {
	script, err := filepath.Abs("../../scripts/sync.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []string{"missing", "unchanged", "different", "denied", "upload-failed"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "dist"), 0755); err != nil {
				t.Fatal(err)
			}
			for file, content := range map[string]string{
				"dist/fjord-1.0.0.tgz": "archive",
				"dist/index.yaml":      "index",
				"index.html":           "page",
			} {
				if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			mock := `#!/usr/bin/env bash
set -eu
case "$*" in
  *"s3api head-object"*)
    case "$SCENARIO" in
      missing|upload-failed) echo "An error occurred (404)" >&2; exit 1;;
      unchanged)
        digest="$(sha256sum dist/fjord-1.0.0.tgz | cut -d ' ' -f 1)"
        printf '{"Metadata":{"sha256":"%s"}}\n' "$digest";;
      different) echo '{"Metadata":{"sha256":"different"}}';;
      denied) echo "An error occurred (403)" >&2; exit 1;;
    esac;;
  *"s3 cp dist/fjord-1.0.0.tgz"*)
    if test "$SCENARIO" = upload-failed; then exit 1; fi
    echo archive >> "$UPLOAD_LOG";;
  *"s3 cp index.html"*) echo page >> "$UPLOAD_LOG";;
  *"s3 cp dist/index.yaml"*) echo index >> "$UPLOAD_LOG";;
  *) echo unexpected >&2; exit 1;;
esac
`
			if err := os.WriteFile(filepath.Join(dir, "aws"), []byte(mock), 0755); err != nil {
				t.Fatal(err)
			}
			logfile := filepath.Join(dir, "uploads")
			cmd := exec.Command("bash", script)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(),
				"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"R2_ENDPOINT=https://test.invalid", "R2_BUCKET=test",
				"AWS_ACCESS_KEY_ID=test", "AWS_SECRET_ACCESS_KEY=test",
				"SCENARIO="+scenario, "UPLOAD_LOG="+logfile)
			out, err := cmd.CombinedOutput()
			expectedUploads := map[string]string{
				"missing":   "archive\npage\nindex\n",
				"unchanged": "page\nindex\n",
			}[scenario]
			if expectedUploads != "" && err != nil {
				t.Fatalf("%s: %v", out, err)
			}
			if expectedUploads == "" && err == nil {
				t.Fatal("failure was ignored")
			}
			uploads, _ := os.ReadFile(logfile)
			if expectedUploads != "" {
				if string(uploads) != expectedUploads {
					t.Fatalf("uploads = %q, want %q", uploads, expectedUploads)
				}
			} else if strings.Contains(string(uploads), "index") {
				t.Fatal("index published after failure")
			}
		})
	}
}

func TestVerifyPublicRepositoryChecksIndexAndArchives(t *testing.T) {
	script, err := filepath.Abs("../../scripts/verify-public.sh")
	if err != nil {
		t.Fatal(err)
	}
	const index = "apiVersion: v1\nentries:\n  fjord:\n  - name: fjord\n    version: 1.0.0\n"
	for _, scenario := range []struct {
		name        string
		publicIndex string
	}{
		{name: "stale index", publicIndex: "apiVersion: v1\nentries: {}\n"},
		{name: "matching index", publicIndex: index},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, subdir := range []string{"dist", "public"} {
				if err := os.Mkdir(filepath.Join(dir, subdir), 0755); err != nil {
					t.Fatal(err)
				}
			}
			for file, content := range map[string]string{
				"dist/index.yaml":        index,
				"public/index.yaml":      scenario.publicIndex,
				"dist/fjord-1.0.0.tgz":   "archive",
				"public/fjord-1.0.0.tgz": "archive",
			} {
				if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			for file, content := range map[string]string{
				"helm": "#!/usr/bin/env bash\nexit 0\n",
				"curl": `#!/usr/bin/env bash
set -eu
while [[ "$1" != https://charts.nerdswhofish.com/* ]]; do
  shift
done
test "$2" = --output
cp "public/${1##*/}" "$3"
`,
			} {
				if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0755); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("bash", script)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(),
				"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"RUNNER_TEMP="+dir)
			out, err := cmd.CombinedOutput()
			if scenario.publicIndex != index {
				if err == nil || !strings.Contains(string(out), "Public Helm index differs") {
					t.Fatalf("expected a public index mismatch, got %v: %s", err, out)
				}
				return
			}
			if err != nil {
				t.Fatalf("%s: %v", out, err)
			}
			if _, err := os.Stat(filepath.Join(dir, "downloaded-chart.tgz")); err != nil {
				t.Fatalf("archive was not downloaded: %v", err)
			}
		})
	}
}
