package main

import (
	"strings"
	"testing"
)

// Each token is one kind of character: Latin letters or digits, CJK, or
// something else. A space belongs between a Latin token and a CJK token, in
// either order, and nowhere else.
var autospaceTokens = []struct{ text, kind string }{
	{"Go", "latin"}, {"OGP", "latin"}, {"2026", "latin"}, {"Hello", "latin"}, {"café", "latin"},
	{"日本語", "cjk"}, {"ひらがな", "cjk"}, {"カタカナ", "cjk"}, {"で", "cjk"}, {"を", "cjk"}, {"生成", "cjk"}, {"年", "cjk"},
	{" ", "other"}, {"、", "other"}, {"。", "other"}, {"-", "other"}, {"!", "other"},
}

func TestAutospaceSpacesLatinFromCJKOnly(t *testing.T) {
	var walk func(input, want, last string, depth int)
	walk = func(input, want, last string, depth int) {
		if got := autospace(input); got != want {
			t.Errorf("autospace(%q) = %q, want %q", input, got, want)
		}
		if got := autospace(want); got != want {
			t.Errorf("autospace is not idempotent: %q", got)
		}
		if depth == 3 {
			return
		}
		for _, tok := range autospaceTokens {
			sep := ""
			if (last == "latin" && tok.kind == "cjk") || (last == "cjk" && tok.kind == "latin") {
				sep = " "
			}
			walk(input+tok.text, want+sep+tok.text, tok.kind, depth+1)
		}
	}
	walk("", "", "", 0)
}

// characters are the characters of each kind.
var characters = map[string]string{
	"latin": "azAZ09éßÿ",
	"cjk":   "日年々あんゝアンヶーヽ゛ヿ",
	"other": " 、。-!:「・゠１Ａｂ\n",
}

func TestIsLatinTakesLettersAndDigits(t *testing.T) {
	for kind, runes := range characters {
		for _, r := range runes {
			if got := isLatin(r); got != (kind == "latin") {
				t.Errorf("isLatin(%q) = %v", r, got)
			}
		}
	}
}

func TestIsCJKTakesKanjiAndKana(t *testing.T) {
	for kind, runes := range characters {
		for _, r := range runes {
			if got := isCJK(r); got != (kind == "cjk") {
				t.Errorf("isCJK(%q) = %v", r, got)
			}
		}
	}
}

func TestBoundaryIsBetweenLatinAndCJK(t *testing.T) {
	for kindA, runesA := range characters {
		for kindB, runesB := range characters {
			want := kindA != kindB && kindA != "other" && kindB != "other"
			for _, a := range runesA {
				for _, b := range runesB {
					if got := boundary(a, b); got != want {
						t.Errorf("boundary(%q, %q) = %v, want %v", a, b, got, want)
					}
				}
			}
		}
	}
}

// titles are title values with how they are spaced.
var titles = []struct{ value, spaced string }{
	{"Goで生成", "Go で生成"}, {"2026年のOGP", "2026 年の OGP"}, {"Go で生成", "Go で生成"}, {"Hello", "Hello"}, {"日本語", "日本語"},
	{"", ""}, {"'", "'"}, {`"`, `"`}, {`"Go"で生成`, `"Go"で生成`}, {"title: Goで", "title: Go で"},
}

// Only the value of the first title line is spaced. The quotes around it, the
// lines before and after it, and later titles stay as they are.
func TestAutospaceTitleSpacesOnlyTheFirstTitle(t *testing.T) {
	afters := []string{"", "tags: [Goで]\n---\nGoで本文\n", "title: Goで本文\n", "---\ntitle: \"Goで本文\"\n"}
	for _, before := range []string{"", "---\n", "---\ndraft: true\nsubtitle: Goで\n"} {
		for _, after := range afters {
			for _, key := range []string{"title:", "title: ", "title: \t"} {
				for _, quote := range []string{"", `"`, "'"} {
					for _, title := range titles {
						input := before + key + quote + title.value + quote + "\n" + after
						want := before + key + quote + title.spaced + quote + "\n" + after
						if got := autospaceTitle(input); got != want {
							t.Errorf("autospaceTitle(%q) = %q, want %q", input, got, want)
						}
					}
				}
			}
		}
	}
	for _, input := range []string{"", "---\ntags: [Goで]\n---\n", "---\nsubtitle: Goで\n---\nGoで本文\n"} {
		if got := autospaceTitle(input); got != input {
			t.Errorf("autospaceTitle(%q) = %q, want no change", input, got)
		}
	}
}

// heads are the fields of front matter, and bodies what follows its closing
// fence, some of which look like front matter themselves.
var (
	heads  = []string{"title: Hello\n", "title: Hello\ndraft: true\n", "\ntitle: a --- b\n", "description: |\n  ---\n"}
	bodies = []string{"", "Body\n", "---\ntitle: Other\n---\n", "author: Body\ncategories: Body\ntags: Body\n"}
	// notFrontMatter are texts without a front matter block.
	notFrontMatter = []string{"", "Body\n", "title: Hello\n", "---\ntitle: Hello\n", "\n---\ntitle: Hello\n---\n", "--- \ntitle: Hello\n---\n"}
)

func TestFrontMatterSplitsAtTheClosingFence(t *testing.T) {
	for _, head := range heads {
		for _, body := range bodies {
			input := "---\n" + head + "---\n" + body
			gotHead, gotBody, ok := frontMatter(input)
			if gotHead != head || gotBody != "---\n"+body || !ok {
				t.Errorf("frontMatter(%q) = %q, %q, %v", input, gotHead, gotBody, ok)
			}
		}
	}
	for _, input := range notFrontMatter {
		if head, body, ok := frontMatter(input); head != "" || body != input || ok {
			t.Errorf("frontMatter(%q) = %q, %q, %v; want none", input, head, body, ok)
		}
	}
}

// The line goes at the end of the front matter when the key is not there. A
// key that is indented, longer or in the body is another one.
func TestInsertFieldAddsOnlyAKeyThatIsAbsent(t *testing.T) {
	const line = "tags: [Go]"
	fields := []struct {
		text string
		has  bool
	}{
		{"", false}, {"tags: [Hugo]\n", true}, {"tags:\n  - Hugo\n", true}, {"  tags: [Hugo]\n", false}, {"mytags: 1\n", false}, {"tagset: 1\n", false},
	}
	for _, head := range heads {
		for _, field := range fields {
			for _, body := range bodies {
				input := "---\n" + field.text + head + "---\n" + body
				want := input
				if !field.has {
					want = "---\n" + field.text + head + line + "\n---\n" + body
				}
				if got := insertField(input, "tags", line); got != want {
					t.Errorf("insertField(%q) = %q, want %q", input, got, want)
				}
			}
		}
	}
	for _, input := range notFrontMatter {
		if got := insertField(input, "tags", line); got != input {
			t.Errorf("insertField(%q) = %q, want no change", input, got)
		}
	}
}

// Each field tcardgen requires is added when the article omits it, and left
// as the article has it otherwise.
func TestEnsureFieldsAddsWhatTheArticleOmits(t *testing.T) {
	for _, head := range heads {
		for _, author := range []string{"", "author: [Alice]\n"} {
			for _, categories := range []string{"", "categories: [Notes]\n"} {
				for _, body := range bodies {
					input := "---\n" + author + head + categories + "---\n" + body
					want := "---\n" + author + head + categories
					if author == "" {
						want += "author: [\"@iwamot\"]\n"
					}
					if categories == "" {
						want += "categories: [\"Articles\"]\n"
					}
					want += "---\n" + body
					if got := ensureFields(input); got != want {
						t.Errorf("ensureFields(%q) = %q, want %q", input, got, want)
					}
				}
			}
		}
	}
	for _, input := range notFrontMatter {
		if got := ensureFields(input); got != input {
			t.Errorf("ensureFields(%q) = %q, want no change", input, got)
		}
	}
}

// tagForms are the ways front matter writes tags, with whether each names one
// and what of it is another field.
var tagForms = []struct {
	text  string
	has   bool
	other string
}{
	{"", false, ""},
	{"tags: [Go, Hugo]\n", true, ""},
	{"tags: []\n", false, ""},
	{"tags: [  ]\n", false, ""},
	{"tags:\n  - Go\n", true, ""},
	{"tags:\n\n  - Go\n", true, ""},
	{"tags:\n  - \n", false, ""},
	{"tags:\n  value\n", false, ""},
	{"tags:\ntitle: Hello\n  - not a tag\n", false, "title: Hello\n  - not a tag\n"},
	{"tags:\n", false, ""},
	{"tags:\n- Go\n- Hugo\n", true, ""},
	{"tags:\n- \n-\n", false, ""},
	{"tags:\n-\n- Go\n", true, ""},
	{"tags: [] # none yet\n", false, ""},
	{"tags: # none yet\n", false, ""},
	{"tags: # one\n  - Go # the language\n", true, ""},
	{"tags:\n  - # none yet\n", false, ""},
	{"tags: [\"C #1\"]\n", true, ""},
	{"tags:\n- C#\n", true, ""},
	{"tags: Go\n", true, ""},
	{"tags:\nauthor:\n- me\n", false, "author:\n- me\n"},
}

// tagContexts are the fields that may sit around tags in the same front matter.
var tagContexts = [][2]string{{"", ""}, {"title: T\n", ""}, {"", "draft: true\n"}, {"title: T\n", "draft: true\n"}}

// Tags and the other fields are told apart in the order they are written, and
// nothing is lost.
func TestSplitTagsPartsTheTagsFromTheOtherFields(t *testing.T) {
	for _, form := range tagForms {
		for _, around := range tagContexts {
			written := strings.TrimSuffix(form.text, form.other)
			tags, others := splitTags(around[0] + form.text + around[1])
			if tags != written || others != around[0]+form.other+around[1] {
				t.Errorf("splitTags(%q) = %q, %q", around[0]+form.text+around[1], tags, others)
			}
		}
	}
}

func TestHasTagsIgnoresTheFieldsAround(t *testing.T) {
	for _, form := range tagForms {
		for _, around := range tagContexts {
			head := around[0] + form.text + around[1]
			if got := hasTags(head); got != form.has {
				t.Errorf("hasTags(%q) = %v, want %v", head, got, form.has)
			}
		}
	}
}

// Whatever the front matter says under tags gives way to one tag at its end.
// The other fields and the body stay as they are.
func TestWithPlaceholderTagsGivesOneTagAndKeepsTheRest(t *testing.T) {
	tagBodies := append([]string{"```yaml\ntags: []\n```\n", "---\ntags: []\n---\n"}, bodies...)
	for _, form := range tagForms {
		for _, around := range tagContexts {
			if around[0]+form.text+around[1] == "" {
				// Every article's front matter holds at least its title.
				continue
			}
			for _, body := range tagBodies {
				input := "---\n" + around[0] + form.text + around[1] + "---\n" + body
				want := "---\n" + around[0] + form.other + around[1] + "tags: [\"x\"]\n---\n" + body
				if got := withPlaceholderTags(input); got != want {
					t.Errorf("withPlaceholderTags(%q) = %q, want %q", input, got, want)
				}
			}
		}
	}
	for _, input := range notFrontMatter {
		if got := withPlaceholderTags(input); got != input {
			t.Errorf("withPlaceholderTags(%q) = %q, want no change", input, got)
		}
	}
}

// Whatever an article leaves out, its card source has a spaced title and every
// field tcardgen requires. The tags it names stay as they are, and the body
// does too.
func TestCardSourceHasEveryFieldAndKeepsTheBody(t *testing.T) {
	for _, form := range tagForms {
		for _, author := range []string{"", "author: [Alice]\n"} {
			for _, body := range bodies {
				article := "---\ntitle: Goで生成\n" + form.text + author + "---\n" + body
				tags, _ := splitTags(form.text)
				fields := "title: Go で生成\n" + tags + form.other + author
				if !form.has {
					fields = "title: Go で生成\n" + form.other + author
				}
				if author == "" && !strings.Contains(form.other, "author:") {
					fields += "author: [\"@iwamot\"]\n"
				}
				fields += "categories: [\"Articles\"]\n"
				if !form.has {
					fields += "tags: [\"x\"]\n"
				}
				want := "---\n" + fields + "---\n" + body
				if got, withTags := cardSource(article); got != want || withTags != form.has {
					t.Errorf("cardSource(%q) = %q, %v; want %q, %v", article, got, withTags, want, form.has)
				}
			}
		}
	}
}
