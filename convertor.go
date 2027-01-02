package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"os/exec"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
)

var (
	//go:embed templates/*.html
	templateFS embed.FS

	ghPageTemplate     = parsePage("github.html")
	markedPageTemplate = parsePage("marked.html")
)

// parsePage parses a page together with the shared sidebars and footer.
func parsePage(name string) *template.Template {
	crtPaths := func(patterns ...string) (paths []string) {
		for _, p := range patterns {
			paths = append(paths, "templates/"+p)
		}
		return
	}

	return template.Must(template.ParseFS(templateFS,
		crtPaths(name, "nav-sidebar.html", "content-sidebar.html", "footer.html")...),
	)
}

// convertMarkdownToHTML uses marked by default unless --github is set.
// If marked conversion fails, it falls back to the GitHub API.
func convertMarkdownToHTML(page Page, md []byte) (html []byte, err error) {
	if !useGithub {
		html, err = markedConvertMarkdownToHTML(page, md)
		if err == nil {
			return
		}
		log.Warn.Printf("failed to convert markdown to html with github api: %v", err)
		log.Info.Println("falling back to marked")
	}

	return ghConvertMarkdownToHTML(page, md)
}

// markedConvertMarkdownToHTML converts with the marked CLI.
//
// https://github.com/markedjs/marked
func markedConvertMarkdownToHTML(page Page, md []byte) ([]byte, error) {
	cmd := exec.Command("marked")
	cmd.Stdin = bytes.NewReader(md)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, fmt.Errorf("marked executable not found in PATH; is it installed? (install with: npm install -g marked)")
		}
		return nil, fmt.Errorf("%w: stderr=%q", err, stderr.String())
	}

	page.MarkdownHTML = template.HTML(stdout.String())

	var buff bytes.Buffer
	err := markedPageTemplate.Execute(&buff, page)
	return buff.Bytes(), err
}

// ghConvertMarkdownToHTML converts with the GitHub markdown API.
//
// https://docs.github.com/en/rest/markdown/markdown
func ghConvertMarkdownToHTML(page Page, md []byte) ([]byte, error) {
	reqData := must.Eval(json.Marshal(map[string]string{"text": string(md)}))
	req := must.Eval(http.NewRequest(http.MethodPost, "https://api.github.com/markdown", bytes.NewReader(reqData)))

	if ghToken := os.Getenv("GH_TOKEN"); ghToken != "" {
		req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", ghToken))
	} else {
		log.Warn.Println("No GitHub token configured, limited to 60 requests/hour. Set GH_TOKEN in .env to raise it.")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api: %s: %s", resp.Status, body)
	}

	page.MarkdownHTML = template.HTML(body)

	var buff bytes.Buffer
	err = ghPageTemplate.Execute(&buff, page)
	return buff.Bytes(), err
}
