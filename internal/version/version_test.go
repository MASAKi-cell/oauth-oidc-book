package version_test

import (
	"testing"

	"oauth-oidc-book/internal/version"
)

func TestVersion(t *testing.T) {
	v := version.Version()
	if v == "" {
		t.Error("version should not be empty")
	}
}
