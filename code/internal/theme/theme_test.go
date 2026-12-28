package theme

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"testing"
)

var title = regexp.MustCompile(`<title>([^<]*)</title>`)

// images reads every SVG in dir and returns each file's <title>.
func images(t *testing.T, dir string) map[string]string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.svg"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		m := title.FindSubmatch(b)
		if m == nil {
			t.Errorf("%s has no <title>", f)
			continue
		}
		out[filepath.Base(f)] = string(m[1])
	}
	return out
}

// REQ-010-AC6, AC10: every theme has every card and the back, with the same
// titles as Classic, so alt text and IDs match in every theme.
func TestEveryThemeHasAPictureOfEveryCard(t *testing.T) {
	classic := images(t, filepath.Join("..", "..", "web", "public", "cards"))
	if len(classic) != 55 {
		t.Fatalf("classic has %d images, want 55", len(classic))
	}
	for _, id := range IDs {
		if id == Default {
			continue
		}
		got := images(t, filepath.Join("..", "..", "web", "public", "themes", id))
		var names []string
		for n := range classic {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if tt, ok := got[n]; !ok {
				t.Errorf("%s: %s missing", id, n)
			} else if tt != classic[n] {
				t.Errorf("%s/%s: title %q, want %q", id, n, tt, classic[n])
			}
		}
		if len(got) != len(classic) {
			t.Errorf("%s has %d images, want %d", id, len(got), len(classic))
		}
	}
}

// REQ-010-AC12
func TestUnknownThemeFallsBackToClassic(t *testing.T) {
	for _, id := range IDs {
		if !Valid(id) || OrDefault(id) != id {
			t.Errorf("%s should be valid", id)
		}
	}
	for _, id := range []string{"", "Classic", "../cards", "removed"} {
		if Valid(id) || OrDefault(id) != Default {
			t.Errorf("%q should not be valid", id)
		}
	}
}
