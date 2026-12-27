package echo_test

import (
	"testing"

	"github.com/xihanfun/framework-sdk-go/examples/echo"
	"github.com/xihanfun/framework-sdk-go/internal/conformance"
)

// TestEchoPassesTheConformanceSuite 构建 echo-go，用 xihan plugin verify 跑全部用例。
// echo-go 声明了每个用例要用的能力，所以不许任何跳过；故意崩溃的 echoes.crash 排除在外。
func TestEchoPassesTheConformanceSuite(t *testing.T) {
	directory := conformance.BuildPlugin(t, "echo-go", "./cmd/echo-go", echo.Manifest)
	conformance.VerifyPlugin(t, directory, nil,
		"--config", `{"greeting":"hello"}`,
		"--sample", `echoes.create={"text":"conformance"}`,
		"--exclude", "echoes.crash",
		"--envelopes", "events.list")
}
