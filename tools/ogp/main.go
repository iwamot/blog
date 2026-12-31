// Command ogp generates OGP card images (ogp.png) for Hugo article bundles
// using tcardgen. Pass one or more article directories or index.md paths, and
// run it at the root of the repository.
//
// The site relies on CSS `text-autospace` to space Japanese against Latin and
// numeric text, so article titles are written without manual spaces. tcardgen
// renders titles literally, so this command inserts the same spacing into the
// title before generation.
//
// Hugo converts the front matter to JSON first, so it is read here the way the
// site reads it. Each card is generated from a temporary file that holds only
// what tcardgen needs, and written next to its article as ogp.png. The article
// files are not modified — `images: ["ogp.png"]` is expected to be in the front
// matter already.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

const (
	fontDir    = "assets/tcardgen/font"
	configFile = "assets/tcardgen/config.yaml"
	outputName = "ogp.png"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: ogp <article-dir|index.md>...")
		os.Exit(2)
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ogp:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	tmp, err := os.MkdirTemp("", "ogp")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	articles, err := find(args)
	if err != nil {
		return err
	}
	converted := filepath.Join(tmp, "converted")
	if err := convert(converted); err != nil {
		return err
	}
	notagsConfig, err := writeNotagsConfig(tmp)
	if err != nil {
		return err
	}

	tagged, untagged := filepath.Join(tmp, "tagged"), filepath.Join(tmp, "untagged")
	for _, dir := range []string{tagged, untagged} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			return err
		}
	}
	if err := writeSources(articles, converted, tagged, untagged); err != nil {
		return err
	}

	out := filepath.Join(tmp, "out")
	if err := os.Mkdir(out, 0o755); err != nil {
		return err
	}
	if err := generate(configFile, tagged, out); err != nil {
		return err
	}
	if err := generate(notagsConfig, untagged, out); err != nil {
		return err
	}
	return place(articles, out)
}

// writeSources writes what each card is generated from, named after the place
// of its article in articles, to tagged or to untagged.
func writeSources(articles []string, converted, tagged, untagged string) error {
	for i, article := range articles {
		source, err := os.ReadFile(filepath.Join(converted, article))
		if err != nil {
			return err
		}
		content, withTags, err := cardSource(string(source))
		if err != nil {
			return fmt.Errorf("%s: %w", article, err)
		}
		dir := untagged
		if withTags {
			dir = tagged
		}
		if err := os.WriteFile(filepath.Join(dir, strconv.Itoa(i)+".md"), []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// find gives the index.md of each argument, relative to the current directory.
// A path that does not exist, such as an unmatched glob, is left out.
func find(args []string) ([]string, error) {
	root, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	var articles []string
	for _, arg := range args {
		info, err := os.Stat(arg)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		path, err := filepath.Abs(articlePath(arg, info.IsDir()))
		if err != nil {
			return nil, err
		}
		article, err := filepath.Rel(root, path)
		if err != nil {
			return nil, err
		}
		articles = append(articles, article)
	}
	return articles, nil
}

// convert writes a copy of the site's content to dir, with the front matter of
// each page as JSON.
func convert(dir string) error {
	output, err := exec.Command("hugo", "convert", "toJSON", "--output", dir).CombinedOutput()
	if err != nil {
		return fmt.Errorf("hugo convert: %w\n%s", err, output)
	}
	return nil
}

// writeNotagsConfig writes the drawing config with the tag row turned off, and
// gives its path.
func writeNotagsConfig(dir string) (string, error) {
	config, err := os.ReadFile(configFile)
	if err != nil {
		return "", err
	}
	notags, ok := withTagsDisabled(string(config))
	if !ok {
		return "", fmt.Errorf("%s: no enabled-true line found to derive the no-tags config", configFile)
	}
	path := filepath.Join(dir, "config-notags.yaml")
	return path, os.WriteFile(path, []byte(notags), 0o644)
}

// generate renders every card source in dir in one tcardgen process, which
// loads the fonts only once, and writes <basename>.png to out. It goes on when
// tcardgen fails, since that made the other cards: place names the missing ones.
func generate(config, dir, out string) error {
	sources, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil || len(sources) == 0 {
		return err
	}
	args := append([]string{"-f", fontDir, "-c", config, "-o", out + "/"}, sources...)
	cmd := exec.Command("tcardgen", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tcardgen:", err)
	}
	return nil
}

// place copies each card next to its article, and names the articles that
// tcardgen made no card for.
func place(articles []string, out string) error {
	var missing []string
	for i, article := range articles {
		card, err := os.ReadFile(filepath.Join(out, strconv.Itoa(i)+".png"))
		if os.IsNotExist(err) {
			missing = append(missing, article)
			continue
		}
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(filepath.Dir(article), outputName), card, 0o644); err != nil {
			return err
		}
	}
	return noCards(missing)
}
