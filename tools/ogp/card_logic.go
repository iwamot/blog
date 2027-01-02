package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// articlePath is the article an argument names: the index.md of a directory,
// or the file itself.
func articlePath(arg string, isDir bool) string {
	if isDir {
		return filepath.Join(arg, "index.md")
	}
	return arg
}

var enabledTrue = regexp.MustCompile(`(?m)^(\s*)enabled: true[ \t]*$`)

// withTagsDisabled returns the drawing config with the tag row turned off, or
// false when it turns nothing on. Only the tags block enables itself, so
// flipping every enabled-true line is safe.
func withTagsDisabled(config string) (string, bool) {
	return enabledTrue.ReplaceAllString(config, "${1}enabled: false"), enabledTrue.MatchString(config)
}

// frontMatter is what a card takes from its article.
type frontMatter struct {
	Title string   `json:"title"`
	Date  string   `json:"date,omitempty"`
	Tags  []string `json:"tags"`
}

// cardFrontMatter is what tcardgen reads.
type cardFrontMatter struct {
	frontMatter
	Author     string   `json:"author"`
	Categories []string `json:"categories"`
}

// cardSource gives the text a card is generated from, and whether the card
// shows tags. The article is one whose front matter Hugo wrote as JSON.
//
// tcardgen requires an author, a category and a tag. The card shows neither of
// the first two, and a card for an article without tags is drawn with the tag
// row turned off, so what they say does not matter.
func cardSource(article string) (content string, withTags bool, err error) {
	var front frontMatter
	if err := json.NewDecoder(strings.NewReader(article)).Decode(&front); err != nil {
		return "", false, err
	}
	front.Title = autospace(front.Title)
	withTags = strings.Join(front.Tags, "") != ""
	if !withTags {
		front.Tags = []string{"x"}
	}
	source, err := json.Marshal(cardFrontMatter{front, "@iwamot", []string{"Articles"}})
	return string(source) + "\n", withTags, err
}

// sourcePath is the file that the card of the i-th article is generated from.
// The cards that show tags are drawn apart from the others.
func sourcePath(tagged, untagged string, withTags bool, i int) string {
	dir := untagged
	if withTags {
		dir = tagged
	}
	return filepath.Join(dir, strconv.Itoa(i)+".md")
}

// cardArgs are the arguments that have tcardgen draw a card for each source
// into the out directory.
func cardArgs(config, out string, sources []string) []string {
	return append([]string{"-f", fontDir, "-c", config, "-o", out + "/"}, sources...)
}

// cardPath is the file that tcardgen writes the card of the i-th article to: it
// names a card after its source.
func cardPath(out string, i int) string {
	return filepath.Join(out, strconv.Itoa(i)+".png")
}

// noCards is the error that names the articles without a card, or nil when
// there are none.
func noCards(articles []string) error {
	if len(articles) == 0 {
		return nil
	}
	dirs := make([]string, len(articles))
	for i, article := range articles {
		dirs[i] = filepath.Dir(article)
	}
	return fmt.Errorf("no card generated for: %s", strings.Join(dirs, ", "))
}

// autospace inserts a single space at every boundary between a Latin/numeric
// rune and a CJK rune. An existing space breaks the boundary, so titles that
// already contain spaces are left unchanged.
func autospace(s string) string {
	var b strings.Builder
	rs := []rune(s)
	for i, r := range rs {
		if i > 0 && boundary(rs[i-1], r) {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func boundary(a, b rune) bool {
	return (isLatin(a) && isCJK(b)) || (isCJK(a) && isLatin(b))
}

// isLatin reports whether r is a Latin letter or a digit. The full-width ones
// are as wide as a kanji and stand next to one without a space.
func isLatin(r rune) bool {
	fullWidth := r >= '\uff00' && r <= '\uffef'
	return unicode.In(r, unicode.Latin) && !fullWidth || (r >= '0' && r <= '9')
}

// isCJK reports whether r is a kanji or in the blocks of kana, which hold
// marks such as the long vowel ー besides the letters. These are what CSS
// Text calls ideographs for text-autospace.
func isCJK(r rune) bool {
	kana := r >= '\u3041' && r <= '\u30ff' && !unicode.IsPunct(r)
	return kana || unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
}
