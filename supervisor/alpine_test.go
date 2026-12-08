package supervisor

import (
	"os"
	"regexp"
	"testing"
)

// alpineTagShape matches an Alpine image tag such as alpine:3.25.
var alpineTagShape = regexp.MustCompile(`^alpine:\d+\.\d+$`)

// TestAlpineImageFromDockerfile checks that AlpineImage is the tag on the FROM
// line of build-image/Dockerfile, read from disk rather than through the embed,
// and that the tag has the shape alpine:<major>.<minor>. The version itself is
// not pinned here, so a Dependabot bump of that Dockerfile does not break it.
func TestAlpineImageFromDockerfile(t *testing.T) {
	raw, err := os.ReadFile("build-image/Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	want := mustAlpineTag(string(raw))
	if AlpineImage != want {
		t.Fatalf("AlpineImage = %q, want %q from build-image/Dockerfile", AlpineImage, want)
	}
	if !alpineTagShape.MatchString(AlpineImage) {
		t.Fatalf("AlpineImage = %q, want shape alpine:<major>.<minor>", AlpineImage)
	}
}
