// Package safety is our own text check: word lists the team edits in the console, plus a few patterns.
package safety

import (
	"regexp"
	"strings"
	"unicode"
)

type Level int

const (
	OK Level = iota
	// Review: a person of the team should look at it.
	Review
	// Refuse: not accepted.
	Refuse
)

// Verdict is the strictest thing found; Found says what it was.
type Verdict struct {
	Level Level
	Found string
}

// Lists are the two word lists, ready to match.
type Lists struct {
	refuse, review []entry
}

// entry is a word or phrase; open means its last word matches any ending ("drug*").
type entry struct {
	text  string
	words []string
	open  bool
}

// NewLists reads the lists as the console saves them: one word or phrase per line.
func NewLists(refuse, review string) Lists {
	return Lists{refuse: parse(refuse), review: parse(review)}
}

func parse(list string) []entry {
	var out []entry
	for _, line := range strings.Split(list, "\n") {
		line = strings.TrimSpace(line)
		if w := words(line); len(w) > 0 {
			out = append(out, entry{text: line, words: w, open: strings.HasSuffix(line, "*")})
		}
	}
	return out
}

// Words checks texts against the two lists only.
func (l Lists) Words(texts ...string) Verdict {
	v := Verdict{}
	for _, text := range texts {
		w := words(text)
		if found := find(l.refuse, w); found != "" {
			return Verdict{Refuse, found}
		}
		if found := find(l.review, w); found != "" && v.Level == OK {
			v = Verdict{Review, found}
		}
	}
	return v
}

// Post checks texts everyone nearby can read: the lists, and contact details that don't belong there.
func (l Lists) Post(texts ...string) Verdict {
	v := l.Words(texts...)
	for _, text := range texts {
		if v.Level != OK {
			break
		}
		if found := contact(text); found != "" {
			v = Verdict{Review, found}
		}
	}
	return v
}

var (
	phoneRe = regexp.MustCompile(`(?:\+|\b0)[\d][\d\s().\-]{6,}\d`)
	linkRe  = regexp.MustCompile(`(?i)https?://|\bwww\.|\b(?:t|wa)\.me/|\bbit\.ly/|[a-z0-9\-]\.(?:com|net|org|info|ru|co\.il)\b`)
	flatRe  = regexp.MustCompile(`(?i)(?:^|[^\p{L}])(?:apt|apartment|flat|ב?דירה|кв|квартира|appartamento)\.?\s*(?:no\.?|מספר|מס'|№|#)?\s*\d`)
)

func contact(text string) string {
	if m := phoneRe.FindString(text); m != "" {
		digits := 0
		for _, r := range m {
			if unicode.IsDigit(r) {
				digits++
			}
		}
		if digits >= 9 && digits <= 15 {
			return "phone number"
		}
	}
	if linkRe.MatchString(text) {
		return "link or email"
	}
	if flatRe.MatchString(text) {
		return "apartment number"
	}
	return ""
}

// words splits a text into lower-case words, without accents and Hebrew vowel marks, and with
// repeated letters taken once ("sexxx" is "sex").
func words(text string) []string {
	var b strings.Builder
	var last rune
	for _, r := range strings.ToLower(text) {
		switch {
		case unicode.Is(unicode.Mn, r):
			continue
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			r = ' '
		case r == last && unicode.IsLetter(r):
			continue
		}
		b.WriteRune(r)
		last = r
	}
	return strings.Fields(b.String())
}

func find(list []entry, text []string) string {
	for _, e := range list {
		for i := 0; i+len(e.words) <= len(text); i++ {
			if e.at(text[i:]) {
				return e.text
			}
		}
	}
	return ""
}

func (e entry) at(text []string) bool {
	for i, want := range e.words {
		open := e.open && i == len(e.words)-1
		if !same(text[i], want, open) && !(i == 0 && same(bare(text[i], want), want, open)) {
			return false
		}
	}
	return true
}

func same(got, want string, open bool) bool {
	return got == want || (open && strings.HasPrefix(got, want))
}

// bare takes off the one or two letters Hebrew writes onto a word: "and", "the", "in", "to", "from".
func bare(got, want string) string {
	at := strings.Index(got, want)
	if at <= 0 {
		return got
	}
	prefix := []rune(got[:at])
	if len(prefix) > 2 {
		return got
	}
	for _, r := range prefix {
		if !strings.ContainsRune("ובהלכמש", r) {
			return got
		}
	}
	return got[at:]
}
