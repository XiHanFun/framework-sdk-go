// Package rules 实现规范里的文法与判定规则（错误码、消息键、操作 ID、激活事件、主题、缓存键、空白字符、
// 握手行与回调端点、协议版本协商、截止时间、回调失败的映射、读入对方写来的错误），SDK 的各个包共用这一份；
// 每条规则都由 spec/conformance/vectors 下的向量验证。原来在规范仓库的 Go 模块里，SDK 用到的部分移到这里（ADR-0404）。
package rules

import (
	"regexp"
	"slices"
)

var (
	errorCodePattern       = regexp.MustCompile(`^[A-Z][A-Z0-9]*_[A-Z][A-Z0-9]*_[0-9]{3}$`)
	operationIDPattern     = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*\.[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	topicPattern           = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,127}$`)
	activationEventPattern = regexp.MustCompile(`^(onStartup|onOperation:[a-z0-9.*-]+|onEvent:[a-z0-9._*-]+)$`)
)

// MaxOperationIDLength 是操作 ID 的最大长度（conventions/operation-ids.md，ADR-0276）；文法只含 ASCII，字符数就是字节数。
const MaxOperationIDLength = 128

// IsErrorCode 判断错误码是否符合 <领域大写>_<KIND>_<NNN>（conventions/error-codes.md）。
func IsErrorCode(code string) bool { return errorCodePattern.MatchString(code) }

// IsOperationID 判断操作 ID 是否符合 <resource>.<verb> 且不超过 MaxOperationIDLength 个字符（conventions/operation-ids.md）。
func IsOperationID(id string) bool {
	return len(id) <= MaxOperationIDLength && operationIDPattern.MatchString(id)
}

// IsTopic 判断消息主题是否符合 RFC-0009 的文法。
func IsTopic(topic string) bool { return topicPattern.MatchString(topic) }

// IsActivationEvent 判断清单的激活事件是否合文法（RFC-0002 解析规则 2 第 3 步，plugin/lifecycle.md §3）：
// onStartup、onOperation:<模式> 或 onEvent:<模式>；onOperation: 的模式是操作 ID 的字符加 *，
// onEvent: 的模式是主题的字符加 *，所以只有它可以带下划线（ADR-0276）。
func IsActivationEvent(event string) bool { return activationEventPattern.MatchString(event) }

// NegotiateVersion 选宿主列表里最高的插件也支持的协议版本；没有交集返回假。
func NegotiateVersion(host, plugin []uint32) (uint32, bool) {
	var selected uint32
	found := false
	for _, candidate := range host {
		if slices.Contains(plugin, candidate) && (!found || candidate > selected) {
			selected = candidate
			found = true
		}
	}
	return selected, found
}
