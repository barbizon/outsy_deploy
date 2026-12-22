package safety

import "testing"

func TestPost(t *testing.T) {
	l := NewLists("paid sex\nקוקאין", "gun\nsex\ndrug*\nסמים\nביט\nнаркот*")
	for text, want := range map[string]Level{
		"Coffee by the sea":                OK,
		"Begun at noon, Essex meetup":      OK,
		"Football 5x5, 18:30, bring 20":    OK,
		"Padel 05-12-2026 at 18:00":        OK,
		"Running group. Come on, it's fun": OK,
		"נפגשים בבית קפה":                  OK,
		"הביטחון של כולם":                  OK,
		"Water GUN fight":                  Review,
		"sexxxx party":                     Review,
		"druggist and drugs":               Review,
		"מסיבה עם סמים":                    Review,
		"מסיבה בלי הסמים":                  Review,
		"תשלום בביט":                       Review,
		"Есть наркотики":                   Review,
		"Call me 054-234-5678":             Review,
		"WhatsApp +972 54 234 5678":        Review,
		"details at example.com":           Review,
		"join https://t.me/abc":            Review,
		"My place, apt 12":                 Review,
		"אצלי, דירה 5":                     Review,
		"Paid  SEX tonight":                Refuse,
		"יש לי קוקאין":                     Refuse,
	} {
		if got := l.Post(text); got.Level != want {
			t.Errorf("%q: got %v (%s), want %v", text, got.Level, got.Found, want)
		}
	}
}

// A phone number in a private message to the host is fine; bad words are not.
func TestWords(t *testing.T) {
	l := NewLists("cocaine", "")
	if v := l.Words("call me 0542345678"); v.Level != OK {
		t.Errorf("phone in a message: %v", v)
	}
	if v := l.Words("fine", "I have cocaine"); v.Level != Refuse {
		t.Errorf("bad word: %v", v)
	}
}
