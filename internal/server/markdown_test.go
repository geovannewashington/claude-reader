package server

import (
	"strings"
	"testing"
)

func TestTableAlignmentWorksWithCSP(t *testing.T) {
	var html strings.Builder
	if err := markdown.Convert([]byte("| a |\n|--:|\n| 1 |"), &html); err != nil {
		t.Fatal(err)
	}

	got := html.String()
	if !strings.Contains(got, `align="right"`) || strings.Contains(got, "style=") {
		t.Fatalf("unexpected HTML: %s", got)
	}
}
