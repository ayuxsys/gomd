package main

import (
	"html/template"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
)

type Page struct {
	Tree         []*Node
	MarkdownHTML template.HTML
}

type Node struct {
	Name     string
	URL      string // empty for folders
	IsDir    bool
	Children []*Node
}

// BuildTree turns slash-separated file paths into a nested tree.
func BuildTree(paths []string) []*Node {
	root := &Node{IsDir: true}

	for _, p := range paths {
		p = filepath.Join(basePath, p)
		parts := strings.Split(strings.Trim(p, "/"), "/")
		cur := root

		for i, name := range parts {
			isDir := i < len(parts)-1

			var next *Node
			for _, c := range cur.Children {
				if c.Name == name && c.IsDir == isDir {
					next = c
					break
				}
			}

			if next == nil {
				next = &Node{Name: name, IsDir: isDir}
				if !isDir {
					next.URL = (&url.URL{Path: "/" + strings.Join(parts, "/")}).String()
				}
				cur.Children = append(cur.Children, next)
			}
			cur = next
		}
	}

	sortTree(root.Children)
	return root.Children
}

// folders first, then alphabetical
func sortTree(nodes []*Node) {
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].IsDir != nodes[j].IsDir {
			return nodes[i].IsDir
		}
		return nodes[i].Name < nodes[j].Name
	})
	for _, n := range nodes {
		sortTree(n.Children)
	}
}
