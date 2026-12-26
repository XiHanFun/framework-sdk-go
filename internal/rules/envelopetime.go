package rules

import "time"

// ReadEnvelopeTime 按插件协议读 Envelope.time（invocation.md §4，ADR-0293）：空串表示没有这个属性，present 为假、ok 为真；
// 否则与 RFC-0009「信封」第 3 条同一条文法，也就是 ParseDeadline 的读法，读成 UTC 时刻。
// 读不出时 ok 为假：宿主不发布这一项，结果是 MESSAGING_VALIDATION_002 + messaging.envelope.invalid_time，不当作没有时间。
func ReadEnvelopeTime(text string) (instant time.Time, present bool, ok bool) {
	if text == "" {
		return time.Time{}, false, true
	}
	instant, ok = ParseDeadline(text)
	return instant, ok, ok
}
