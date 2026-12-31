package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTemplatesRenderNestedTree(t *testing.T) {
	page := Page{Tree: BuildTree([]string{"notes/a/b/deep file.html", "notes/README.html"})}

	require.Equal(t, "notes", page.Tree[0].Name)
	require.True(t, page.Tree[0].Children[0].IsDir, "folders come first")

	html, err := markedConvertMarkdownToHTML(page, []byte("# hello"))
	if err != nil {
		t.Skip("marked not available:", err)
	}
	require.Contains(t, string(html), "/notes/a/b/deep%20file.html")
}
