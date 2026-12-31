package scanner

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// gitlabScript is the component's job script (templates/diasso-scan.yml).
func gitlabScript(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the component script is POSIX sh")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	p := filepath.Join("..", "..", "templates", "diasso-scan.yml")
	if _, err := os.Stat(p); err != nil { // private repo layout
		p = filepath.Join("..", "..", "public", "diasso-scan", "templates", "diasso-scan.yml")
	}
	y, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(string(y), "  script:\n    - |\n")
	body, _, _ = strings.Cut(body, "\n  artifacts:")
	var script []string
	for _, l := range strings.Split(body, "\n") {
		script = append(script, strings.TrimPrefix(l, "      "))
	}
	return strings.Join(script, "\n")
}

// The GitLab component (templates/diasso-scan.yml) in a merge request pipeline
// must read the baseline from the target branch, not from the MR, and pass
// --fail-on-added so exit 3 fails the job. A fake `go` installs a fake
// diasso-scan that prints the baseline it was given and exits 3.
func TestGitLabComponentMRBaseline(t *testing.T) {
	script := gitlabScript(t)
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	ws, bin := filepath.Join(dir, "ws"), filepath.Join(dir, "bin")
	os.MkdirAll(filepath.Join(ws, ".gitlab"), 0o755)
	os.MkdirAll(bin, 0o755)
	write(t, bin, "go", `#!/bin/sh
cat > "$GOBIN/diasso-scan" <<'EOF'
#!/bin/sh
echo "args: $*"
[ "$1" = --version ] && exit 0
while [ $# -gt 0 ]; do [ "$1" = --diff ] && cat "$2"; shift; done
exit 3
EOF
chmod +x "$GOBIN/diasso-scan"
`)
	os.Chmod(filepath.Join(bin, "go"), 0o755)
	env := []string{"PATH=" + bin + ":" + os.Getenv("PATH"), "HOME=" + dir, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com"}
	git := func(args ...string) {
		c := exec.Command("git", args...)
		c.Dir, c.Env = ws, env
		if b, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
	}
	git("init", "-q", "-b", "main")
	write(t, ws, ".gitlab/ai-subprocessors.json", "BASE-BRANCH-BASELINE\n")
	git("add", ".")
	git("commit", "-qm", "base")
	git("remote", "add", "origin", ws)
	git("checkout", "-qb", "mr")
	write(t, ws, ".gitlab/ai-subprocessors.json", "MR-EDITED-BASELINE\n")
	git("commit", "-qam", "mr edits the baseline")

	cmd := exec.Command("sh", "-c", script)
	cmd.Dir = ws
	cmd.Env = append(env, "CI_PROJECT_DIR="+ws, "CI_PROJECT_ID=1", "CI_SERVER_HOST=gitlab.example.com", "CI_PROJECT_PATH=o/r",
		"CI_COMMIT_SHA=abc", "CI_MERGE_REQUEST_TARGET_BRANCH_NAME=main", "DS_VERSION=v0.5.5", "DS_PATH=.",
		"DS_BASELINE=.gitlab/ai-subprocessors.json", "DS_FAIL_ON_ADDED=true", "DS_REQUIRE_BASELINE=false", "DS_CYCLONEDX=false")
	b, err := cmd.CombinedOutput()
	out := string(b)
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 3 {
		t.Fatalf("want exit 3 from the scanner, got %v\n%s", err, out)
	}
	for _, want := range []string{"BASE-BRANCH-BASELINE", "--fail-on-added", "--repo gitlab.example.com/o/r"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "MR-EDITED-BASELINE") {
		t.Errorf("the MR's own baseline was used:\n%s", out)
	}
}

// With no baseline file the component scans the target branch and compares with
// that; a push to another branch is compared with the default branch.
func TestGitLabComponentNoBaseline(t *testing.T) {
	script := gitlabScript(t)
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	ws, bin := filepath.Join(dir, "ws"), filepath.Join(dir, "bin")
	os.MkdirAll(filepath.Join(ws, "app"), 0o755)
	os.MkdirAll(bin, 0o755)
	write(t, bin, "go", `#!/bin/sh
cat > "$GOBIN/diasso-scan" <<'EOF'
#!/bin/sh
[ "$1" = --version ] && exit 0
d=; f=
while [ $# -gt 0 ]; do case "$1" in --out) o="$2"; shift ;; --diff) d="$2"; shift ;; --fail-on-added) f=1 ;; --) p="$2"; shift ;; esac; shift; done
mkdir -p "$o"; : > "$o/v"; echo '{}' > "$o/ai-subprocessors.json"; rc=0
for v in groq openai; do if grep -rqs --include='*.py' "$v" "$p"; then echo "$v" >> "$o/v"; fi; done
if [ -n "$d" ]; then while read -r v; do grep -qx "$v" "$(dirname "$d")/v" || { echo "added: $v"; [ -n "$f" ] && rc=3; }; done < "$o/v"; fi
exit $rc
EOF
chmod +x "$GOBIN/diasso-scan"
`)
	os.Chmod(filepath.Join(bin, "go"), 0o755)
	env := []string{"PATH=" + bin + ":" + os.Getenv("PATH"), "HOME=" + dir, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com"}
	git := func(args ...string) string {
		c := exec.Command("git", args...)
		c.Dir, c.Env = ws, env
		b, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
		return string(b)
	}
	git("init", "-q", "-b", "main")
	write(t, ws, "a.py", "groq\n")
	git("add", ".")
	git("commit", "-qm", "base")
	git("remote", "add", "origin", ws)
	git("checkout", "-qb", "mr")
	write(t, ws, "app/b.py", "openai\n")
	git("add", ".")
	git("commit", "-qm", "adds a vendor")
	mr, push := "CI_MERGE_REQUEST_TARGET_BRANCH_NAME=main", "CI_COMMIT_BRANCH=mr"
	for _, c := range []struct {
		name string
		env  []string
		code int
		want string
		not  string
	}{
		{"merge request", []string{mr}, 3, "added: openai", "added: groq"},
		{"push to a branch", []string{push}, 3, "compared with a scan of main", "added: groq"},
		{"a folder the branch adds", []string{mr, "DS_PATH=app"}, 3, "added: openai", ""},
		{"a baseline that is not there yet", []string{mr, "DS_BASELINE=.gitlab/x.json", "DS_FAIL_ON_ADDED=false"}, 0, "added: openai", ""},
		{"only a list", []string{mr, "DS_FAIL_ON_ADDED=false"}, 0, "", "compare"},
		{"default branch", []string{"CI_COMMIT_BRANCH=main"}, 0, "nothing to compare with", "added:"},
		{"submodules", []string{mr, "GIT_SUBMODULE_STRATEGY=recursive"}, 0, "WARNING: nothing was compared", "added:"},
		{"no such branch", []string{"CI_MERGE_REQUEST_TARGET_BRANCH_NAME=gone"}, 0, "WARNING: nothing was compared", "added:"},
		{"require-baseline", []string{mr, "DS_BASELINE=.gitlab/x.json", "DS_REQUIRE_BASELINE=true"}, 1, "require-baseline is set", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command("sh", "-c", script)
			cmd.Dir = ws
			cmd.Env = append(append([]string{}, env...), "CI_PROJECT_DIR="+ws, "CI_PROJECT_ID=1", "CI_SERVER_HOST=gitlab.example.com", "CI_PROJECT_PATH=o/r",
				"CI_COMMIT_SHA=abc", "CI_DEFAULT_BRANCH=main", "DS_VERSION=v0.5.5", "DS_PATH=.", "DS_BASELINE=", "DS_FAIL_ON_ADDED=true", "DS_REQUIRE_BASELINE=false", "DS_CYCLONEDX=false")
			cmd.Env = append(cmd.Env, c.env...)
			b, _ := cmd.CombinedOutput()
			if out := string(b); cmd.ProcessState.ExitCode() != c.code || !strings.Contains(out, c.want) || c.not != "" && strings.Contains(out, c.not) {
				t.Errorf("exit %d, want %d, %q and not %q:\n%s", cmd.ProcessState.ExitCode(), c.code, c.want, c.not, out)
			}
		})
	}
	if w := git("worktree", "list"); strings.Count(w, "\n") != 1 {
		t.Errorf("worktrees left behind:\n%s", w)
	}
}
