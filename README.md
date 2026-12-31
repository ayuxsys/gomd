# gomd

<p>
    <a href="https://github.com/ayuxsys/gomd/releases"><img src="https://img.shields.io/github/v/release/ayuxsys/gomd?label=release" alt="Version"></a>
    <img src="https://img.shields.io/github/license/ayuxsys/gomd?style=flat-square">
    <img src="https://img.shields.io/github/go-mod/go-version/ayuxsys/gomd?style=flat-square">
    <a href="https://pkg.go.dev/github.com/ayuxsys/gomd"><img src="https://pkg.go.dev/badge/github.com/ayuxsys/gomd.svg" alt="Go Reference"></a>
</p>

Turn a folder of Markdown into a browsable website, right from your terminal. 📚

![preview](assets/preview.png)

Point `gomd` at a directory and it converts every `.md` file to HTML with
GitHub styling and a file-tree sidebar. Then it can serve the result, too.

* **GitHub look**, with light and dark mode
* **File tree sidebar** that highlights the page you're on
* **Syntax highlighting** via [starry-night][starry] (with `marked`)
* **Assets come along**: images, fonts, media, PDFs and more
* **Two converters**: [marked][marked] by default, the GitHub API as backup
* **Built-in web server**, one flag away

## Installation

Download a binary from the [releases page](https://github.com/ayuxsys/gomd/releases), or install with Go:

```bash
go install github.com/ayuxsys/gomd@latest
```

You'll also want [marked][marked]:

```bash
npm install -g marked
```

No `marked`? `gomd` falls back to the [GitHub Markdown API][ghapi].

Or build from source:

```bash
git clone https://github.com/ayuxsys/gomd.git
cd gomd
go build
```

## Usage
Convert a folder and serve it with one command:
```bash
gomd -t docs -s
```

![gomd converting and serving a folder](assets/usage-demo.gif)

Then visit `http://localhost:8000` and open your docs:

![A converted page with the file tree sidebar](assets/web-preview.png)
You can also run each step on its own:
```bash
gomd -t docs   # convert only
gomd -s        # serve what you've already built
```
The output mirrors your folders, so `docs/guide.md` is served at
`http://localhost:8000/docs/guide.html`.


## Options

| Flag             | Default       | Description                                      |
| ---------------- | ------------- | ------------------------------------------------ |
| `-t`, `--target` |               | Folder containing your Markdown files            |
| `-o`, `--output` | `gomd-output` | Where HTML is written and served from            |
| `-s`, `--serve`  | `false`       | Start a web server                               |
| `-p`, `--port`   | `8000`        | Web server port                                  |
| `--skip`         | `.git`        | Comma-separated directory names to skip          |
| `--assets-ext`   | see below     | Comma-separated asset extensions to copy         |
| `--github`       | `false`       | Use the GitHub API instead of `marked`           |

By default, these assets are copied: `png`, `svg`, `jpg`, `jpeg`, `webp`,
`gif`, `ico`, `avif`, `bmp`, `tiff`, `apng`, `mp4`, `webm`, `mp3`, `wav`,
`ogg`, `woff`, `woff2`, `ttf`, `otf`, `eot`, `json`, `xml`, `txt` and `pdf`.

## GitHub Token

The GitHub API allows 60 requests an hour without a token, and each file is one
request. To raise the limit, set `GH_TOKEN` in your environment or in a `.env`
file:

```bash
GH_TOKEN=your_token_here
```

## Good to Know

* Page styles and highlighting load from CDNs, so viewing needs a connection.
* The GitHub API is optional. By default, `marked` converts your Markdown
  locally, and `starry-night` highlights code in the browser. The API is only
  used with `--github` or if `marked` fails.
* Styles and highlighting load from CDNs. They may work offline if your browser
  still has them cached.
* Only convert Markdown you trust: raw HTML may be passed through to the page.

## Contributing

Issues and pull requests are welcome.

---

Made with ♥️ by [@ayuxsys](https://github.com/ayuxsys)

[marked]: https://github.com/markedjs/marked
[starry]: https://github.com/wooorm/starry-night
[ghapi]: https://docs.github.com/en/rest/markdown/markdown
