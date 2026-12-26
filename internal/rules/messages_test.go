package rules_test

import (
	"encoding/json"
	"testing"

	"github.com/xihanfun/framework-sdk-go/internal/conformance"
	"github.com/xihanfun/framework-sdk-go/internal/rules"
)

func TestMessageKeysFollowTheVectors(t *testing.T) {
	vectors, err := conformance.MessageTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range vectors.Keys.Valid {
		if !rules.IsMessageKey(key) {
			t.Errorf("%q must be a valid message key", key)
		}
	}
	for _, key := range vectors.Keys.Invalid {
		if rules.IsMessageKey(key) {
			t.Errorf("%q must be an invalid message key", key)
		}
	}
	for _, c := range vectors.Describe {
		if !rules.IsMessageKey(c.Key) {
			t.Errorf("describe key %q must be valid", c.Key)
		}
		var arguments map[string]any
		if err := json.Unmarshal(c.Arguments, &arguments); err != nil {
			t.Errorf("describe %q arguments: %v", c.Key, err)
		}
	}
}
