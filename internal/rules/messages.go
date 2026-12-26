package rules

import "regexp"

// MaxMessageKeyLength 是消息键的最大长度（RFC-0010「消息键」，与 .NET 的 MessageTemplate.MaxKeyLength 相同）。
const MaxMessageKeyLength = 128

// messageKeyPattern 是消息键的文法（RFC-0001、RFC-0010）：小写字母开头的点分段，至少两段，每段可含下划线；
// 首段是领域词或应用自定义的小写标识（操作 ID 的资源段把连字符换成下划线后即是，如 tenant_members.list.description）。
var messageKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

// IsMessageKey 判断消息键是否符合文法且不超过 MaxMessageKeyLength（RFC-0010）。
func IsMessageKey(key string) bool {
	return len(key) <= MaxMessageKeyLength && messageKeyPattern.MatchString(key)
}
