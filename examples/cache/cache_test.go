package cache_test

import (
	"testing"

	"github.com/xihanfun/framework-sdk-go/examples/cache"
	"github.com/xihanfun/framework-sdk-go/internal/conformance"
)

// expectedSkips 是 cache-go 应当跳过的用例及其理由；其余用例跳过即失败。
var expectedSkips = map[string]string{
	"event":          "cache-go declares no subscription, so there is nothing to deliver",
	"event-envelope": "cache-go declares no subscription and no operation that echoes the delivered envelopes",
}

// TestCachePassesTheConformanceSuite 构建 cache-go，用 xihan plugin verify 跑协议层全部用例；
// 操作集本身由 caching 包的向量测试覆盖，适配器 + 插件的 CacheStoreConformance 在 XiHan.Framework 里跑。
func TestCachePassesTheConformanceSuite(t *testing.T) {
	directory := conformance.BuildPlugin(t, "cache-go", "./cmd/cache-go", cache.Manifest)
	conformance.VerifyPlugin(t, directory, expectedSkips,
		"--config", `{"defaultTimeToLiveSeconds":60,"maxEntries":1000}`,
		"--sample", `cache-entries.set={"key":"k","value":"aGk="}`,
		"--sample", `cache-entries.try-add={"key":"lock","value":"dA=="}`,
		"--sample", `cache-entries.try-refresh={"key":"lock","expected":"dA==","ttlMs":30000}`,
		"--sample", `cache-entries.try-remove={"key":"lock","expected":"dA=="}`,
		"--sample", `cache-entries.get={"key":"k"}`,
		"--sample", `cache-entries.remove={"key":"k"}`)
}
