package main

import (
	"slices"
	"testing"
)

func TestArticlePath(t *testing.T) {
	for _, tt := range []struct {
		arg   string
		isDir bool
		want  string
	}{
		{"content/articles/a", true, "content/articles/a/index.md"},
		{"content/articles/a/", true, "content/articles/a/index.md"},
		{".", true, "index.md"},
		{"content/articles/a/index.md", false, "content/articles/a/index.md"},
	} {
		if got := articlePath(tt.arg, tt.isDir); got != tt.want {
			t.Errorf("articlePath(%q, %v) = %q, want %q", tt.arg, tt.isDir, got, tt.want)
		}
	}
}

func TestSourcePath(t *testing.T) {
	for _, tt := range []struct {
		tagged, untagged string
		withTags         bool
		i                int
		want             string
	}{
		{"/tmp/ogp1/tagged", "/tmp/ogp1/untagged", true, 0, "/tmp/ogp1/tagged/0.md"},
		{"/tmp/ogp1/tagged", "/tmp/ogp1/untagged", false, 0, "/tmp/ogp1/untagged/0.md"},
		{"/tmp/ogp1/tagged", "/tmp/ogp1/untagged", true, 12, "/tmp/ogp1/tagged/12.md"},
	} {
		if got := sourcePath(tt.tagged, tt.untagged, tt.withTags, tt.i); got != tt.want {
			t.Errorf("sourcePath(%q, %q, %v, %d) = %q, want %q", tt.tagged, tt.untagged, tt.withTags, tt.i, got, tt.want)
		}
	}
}

func TestCardArgs(t *testing.T) {
	for _, tt := range []struct {
		config, out string
		sources     []string
		want        []string
	}{
		{
			"/tmp/ogp1/a.yaml", "/tmp/ogp1/out", []string{"/tmp/ogp1/tagged/0.md", "/tmp/ogp1/tagged/2.md"},
			[]string{"-f", "assets/tcardgen/font", "-c", "/tmp/ogp1/a.yaml", "-o", "/tmp/ogp1/out/", "/tmp/ogp1/tagged/0.md", "/tmp/ogp1/tagged/2.md"},
		},
		{"a b.yaml", "out", nil, []string{"-f", "assets/tcardgen/font", "-c", "a b.yaml", "-o", "out/"}},
	} {
		if got := cardArgs(tt.config, tt.out, tt.sources); !slices.Equal(got, tt.want) {
			t.Errorf("cardArgs(%q, %q, %q) = %q, want %q", tt.config, tt.out, tt.sources, got, tt.want)
		}
	}
}

func TestCardPath(t *testing.T) {
	for _, tt := range []struct {
		out  string
		i    int
		want string
	}{
		{"/tmp/ogp1/out", 0, "/tmp/ogp1/out/0.png"},
		{"/tmp/ogp1/out", 12, "/tmp/ogp1/out/12.png"},
	} {
		if got := cardPath(tt.out, tt.i); got != tt.want {
			t.Errorf("cardPath(%q, %d) = %q, want %q", tt.out, tt.i, got, tt.want)
		}
	}
}

func TestNoCards(t *testing.T) {
	for _, tt := range []struct {
		articles []string
		want     string
	}{
		{[]string{"content/articles/a/index.md"}, "no card generated for: content/articles/a"},
		{[]string{"content/articles/a/index.md", "index.md"}, "no card generated for: content/articles/a, ."},
	} {
		if got := noCards(tt.articles); got == nil || got.Error() != tt.want {
			t.Errorf("noCards(%q) = %v, want %s", tt.articles, got, tt.want)
		}
	}
}

func TestNoCardsMissing(t *testing.T) {
	for _, tt := range []struct{ articles []string }{{nil}, {[]string{}}} {
		if got := noCards(tt.articles); got != nil {
			t.Errorf("noCards(%q) = %v, want none", tt.articles, got)
		}
	}
}

func TestWithTagsDisabled(t *testing.T) {
	for _, tt := range []struct {
		config string
		want   string
		ok     bool
	}{
		{"tags:\n  enabled: true\n  limit: 0\n", "tags:\n  enabled: false\n  limit: 0\n", true},
		{"tags:\n  enabled: true  \n", "tags:\n  enabled: false\n", true},
		{"tags:\n  enabled: true", "tags:\n  enabled: false", true},
		{"info:\n  enabled: false\ntags:\n  enabled: true\n", "info:\n  enabled: false\ntags:\n  enabled: false\n", true},
		{"tags:\n  enabled: false\n", "tags:\n  enabled: false\n", false},
		{"tags:\n  titleCaseEnabled: true\n", "tags:\n  titleCaseEnabled: true\n", false},
		{"# enabled: true\n", "# enabled: true\n", false},
		{"", "", false},
	} {
		if got, ok := withTagsDisabled(tt.config); got != tt.want || ok != tt.ok {
			t.Errorf("withTagsDisabled(%q) = %q, %v; want %q, %v", tt.config, got, ok, tt.want, tt.ok)
		}
	}
}

// The articles are as `hugo convert toJSON` writes them.
func TestCardSource(t *testing.T) {
	for _, tt := range []struct {
		article  string
		content  string
		withTags bool
	}{
		{
			"{\n   \"date\": \"2026-06-20\",\n   \"draft\": true,\n   \"tags\": [\n      \"Goの話\",\n      \"Hugo\"\n   ],\n   \"title\": \"Goで生成\"\n}\n\nGoで本文\n",
			`{"title":"Go で生成","date":"2026-06-20","tags":["Goの話","Hugo"],"author":"@iwamot","categories":["Articles"]}` + "\n",
			true,
		},
		{
			`{"title": "日本語"}` + "\n",
			`{"title":"日本語","tags":["x"],"author":"@iwamot","categories":["Articles"]}` + "\n",
			false,
		},
		// An empty list, and the item of `- ` with nothing after it.
		{
			`{"tags": [], "title": "a"}`,
			`{"title":"a","tags":["x"],"author":"@iwamot","categories":["Articles"]}` + "\n",
			false,
		},
		{
			`{"tags": [null], "title": "a"}`,
			`{"title":"a","tags":["x"],"author":"@iwamot","categories":["Articles"]}` + "\n",
			false,
		},
		{
			`{"tags": null, "title": "a"}`,
			`{"title":"a","tags":["x"],"author":"@iwamot","categories":["Articles"]}` + "\n",
			false,
		},
		// The article's own author and categories are not shown.
		{
			`{"author": ["Alice"], "categories": ["Notes"], "title": "a"}`,
			`{"title":"a","tags":["x"],"author":"@iwamot","categories":["Articles"]}` + "\n",
			false,
		},
		// JSON after the front matter is the body.
		{
			`{"title": "a: \"b\" #1"}` + "\n" + `{"title": "c"}` + "\n",
			`{"title":"a: \"b\" #1","tags":["x"],"author":"@iwamot","categories":["Articles"]}` + "\n",
			false,
		},
	} {
		if got, withTags, err := cardSource(tt.article); got != tt.content || withTags != tt.withTags || err != nil {
			t.Errorf("cardSource(%q) = %q, %v, %v; want %q, %v", tt.article, got, withTags, err, tt.content, tt.withTags)
		}
	}
}

// Front matter that is none, or whose tags are no list as tcardgen needs.
func TestCardSourceRefused(t *testing.T) {
	for _, tt := range []struct{ article string }{
		{""},
		{"Body\n"},
		{"---\ntitle: a\n---\n"},
		{`{"title": "a"`},
		{`{"title": "a", "tags": "Go"}`},
		{`{"title": 1}`},
	} {
		if got, withTags, err := cardSource(tt.article); got != "" || withTags || err == nil {
			t.Errorf("cardSource(%q) = %q, %v, %v; want an error", tt.article, got, withTags, err)
		}
	}
}

func TestAutospace(t *testing.T) {
	for _, tt := range []struct{ s, want string }{
		{"", ""},
		{"Hello", "Hello"},
		{"日本語", "日本語"},
		{"Goで生成", "Go で生成"},
		{"2026年のOGP", "2026 年の OGP"},
		{"日本語Go日本語", "日本語 Go 日本語"},
		{"Go で生成", "Go で生成"},
		{"Go  で", "Go  で"},
		{"Go、日本語", "Go、日本語"},
		{"日本語-Go", "日本語-Go"},
		{"「Go」で", "「Go」で"},
		{"Go\nで", "Go\nで"},
		{"caféで", "café で"},
		{"カードー1", "カードー 1"},
		{"ＯＧＰで", "ＯＧＰで"},
	} {
		if got := autospace(tt.s); got != tt.want {
			t.Errorf("autospace(%q) = %q, want %q", tt.s, got, tt.want)
		}
	}
}

func TestBoundary(t *testing.T) {
	for _, tt := range []struct {
		a, b rune
		want bool
	}{
		{'a', '日', true},
		{'日', 'a', true},
		{'9', 'あ', true},
		{'ー', '0', true},
		{'a', 'Z', false},
		{'日', 'ア', false},
		{'a', ' ', false},
		{' ', '日', false},
		{'。', 'a', false},
		{' ', '-', false},
	} {
		if got := boundary(tt.a, tt.b); got != tt.want {
			t.Errorf("boundary(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestIsLatin(t *testing.T) {
	for _, tt := range []struct {
		r    rune
		want bool
	}{
		{'a', true}, {'z', true}, {'A', true}, {'Z', true}, {'0', true}, {'9', true}, {'é', true}, {'ß', true}, {'ÿ', true},
		{'日', false}, {'年', false}, {'々', false}, {'あ', false}, {'ん', false}, {'ゝ', false}, {'ア', false}, {'ン', false}, {'ヶ', false}, {'ー', false}, {'ヽ', false}, {'゛', false}, {'ヿ', false},
		{' ', false}, {'、', false}, {'。', false}, {'-', false}, {'!', false}, {':', false}, {'「', false}, {'・', false}, {'゠', false}, {'１', false}, {'Ａ', false}, {'ｂ', false}, {'\n', false},
	} {
		if got := isLatin(tt.r); got != tt.want {
			t.Errorf("isLatin(%q) = %v, want %v", tt.r, got, tt.want)
		}
	}
}

func TestIsCJK(t *testing.T) {
	for _, tt := range []struct {
		r    rune
		want bool
	}{
		{'a', false}, {'z', false}, {'A', false}, {'Z', false}, {'0', false}, {'9', false}, {'é', false}, {'ß', false}, {'ÿ', false},
		{'日', true}, {'年', true}, {'々', true}, {'あ', true}, {'ん', true}, {'ゝ', true}, {'ア', true}, {'ン', true}, {'ヶ', true}, {'ー', true}, {'ヽ', true}, {'゛', true}, {'ヿ', true},
		{' ', false}, {'、', false}, {'。', false}, {'-', false}, {'!', false}, {':', false}, {'「', false}, {'・', false}, {'゠', false}, {'１', false}, {'Ａ', false}, {'ｂ', false}, {'\n', false},
	} {
		if got := isCJK(tt.r); got != tt.want {
			t.Errorf("isCJK(%q) = %v, want %v", tt.r, got, tt.want)
		}
	}
}
