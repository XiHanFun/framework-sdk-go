package conformance

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

// pluginCases 是 xihan plugin verify 的全部用例，按执行顺序（spec/conformance/README.md）。
var pluginCases = []string{
	"handshake", "refusal", "session", "lifecycle", "order", "unknown-operation", "declared-operations", "unavailable",
	"event", "event-envelope", "unsubscribed", "stream", "configuration", "stop-early", "stdin",
}

// caseResult 是 xihan plugin verify --json 输出的一项。
type caseResult struct {
	Case       string `json:"case"`
	Passed     bool   `json:"passed"`
	Skipped    bool   `json:"skipped"`
	Message    string `json:"message"`
	DurationMs int64  `json:"durationMs"`
}

// BuildPlugin 把被测包目录下的 source 编译成名为 name 的可执行文件，连同清单放进临时的插件目录，返回这个目录。
func BuildPlugin(t *testing.T, name, source string, manifest []byte) string {
	t.Helper()
	directory := t.TempDir()
	executable := name
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}
	build := exec.Command("go", "build", "-o", filepath.Join(directory, executable), source)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build %s: %v\n%s", source, err, output)
	}
	if err := os.WriteFile(filepath.Join(directory, "xihan.manifest.json"), manifest, 0o600); err != nil {
		t.Fatal(err)
	}
	return directory
}

// VerifyPlugin 用 xihan plugin verify（ADR-0403）以宿主身份核对插件目录，要求全部用例都通过；arguments 是附加的选项。
// expectedSkips 是应当跳过的用例及其理由：名单外的跳过、名单内却没有跳过都算失败。
//
// 命令是 NuGet 上的 .NET 工具，版本钉在仓库根的 .config/dotnet-tools.json，先执行一次 dotnet tool restore。
// 没有 .NET 时失败而不是悄悄跳过，确实要跳过时设 XIHAN_CONFORMANCE_REQUIRED=0。
func VerifyPlugin(t *testing.T, directory string, expectedSkips map[string]string, arguments ...string) {
	t.Helper()
	dotnet, err := exec.LookPath("dotnet")
	if err != nil {
		if os.Getenv("XIHAN_CONFORMANCE_REQUIRED") == "0" {
			t.Skip("dotnet is not on PATH and XIHAN_CONFORMANCE_REQUIRED=0")
		}
		t.Fatal("dotnet is not on PATH; 'xihan plugin verify' is a .NET tool: install the .NET SDK and run 'dotnet tool restore', or set XIHAN_CONFORMANCE_REQUIRED=0 to skip this test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// dotnet 从工作目录往上找工具清单，被测包的目录就在仓库里
	command := exec.CommandContext(ctx, dotnet, append([]string{"tool", "run", "xihan", "plugin", "verify", "--dir", directory, "--json", "--quiet"}, arguments...)...)
	// 第一次运行 dotnet 会在 stdout 上打欢迎语，混进 JSON
	command.Env = append(os.Environ(), "DOTNET_NOLOGO=1")
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	runErr := command.Run()
	var results []caseResult
	if err := json.Unmarshal(stdout.Bytes(), &results); err != nil {
		t.Fatalf("the output is not a JSON array (%v; run: %v)\n%s\n%s", err, runErr, stdout.String(), stderr.String())
	}

	ran := make([]string, 0, len(results))
	for _, r := range results {
		ran = append(ran, r.Case)
		// 跳过也记为通过，所以先看 Skipped
		reason, expected := expectedSkips[r.Case]
		switch {
		case r.Skipped && expected:
			t.Logf("%s: skipped as expected (%s): %s", r.Case, reason, r.Message)
		case r.Skipped:
			t.Errorf("%s: skipped: %s", r.Case, r.Message)
		case !r.Passed:
			t.Errorf("%s: %s", r.Case, r.Message)
		case expected:
			t.Errorf("%s: expected to be skipped but was not; update the expected skips", r.Case)
		default:
			t.Logf("%s: passed in %dms", r.Case, r.DurationMs)
		}
	}
	// 少跑、多跑或换了次序都算失败
	if !slices.Equal(ran, pluginCases) {
		t.Errorf("ran %v, want every case in order: %v", ran, pluginCases)
	}
	if runErr != nil {
		t.Errorf("xihan plugin verify: %v\n%s", runErr, stderr.String())
	}
}
