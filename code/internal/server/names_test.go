package server

import (
	"context"
	"testing"

	"github.com/jigneshvasoya/uno-game/code/internal/store"
)

// REQ-004-AC15
func TestNewNamesUseOrdinaryLettersOfOneAlphabet(t *testing.T) {
	const ordinary, alphabet, some = "Use ordinary letters and the digits 0 to 9 in your name.",
		"Use letters of one alphabet in your name.", "Your name needs a letter or a digit."
	for name, want := range map[string]string{
		"Maya": "", "José 2": "", "O'Neil-Smith Jr.": "", "Đặng Thùy": "", "Łukasz": "", "İpek Işık": "",
		"Мария": "", "Γιώργος": "", "Արամ": "", "محمد": "", "דוד": "",
		"田中さくら": "", "マリー": "", "김민준": "", "金민준": "", "小明ㄅ": "", "007": "", "Məmməd": "", "Əli": "", "〆木": "",
		"Mаya":       alphabet, // with a Cyrillic а
		"Αlex":       alphabet, // with a Greek Α
		"Maya明":      alphabet,
		"さくら김":       alphabet,
		"Ｍaya":       ordinary,
		"𝐌aya":       ordinary,
		"ﬁona":       ordinary,
		"Maya٣":      ordinary, // an Arabic 3
		"Ma\u3164ya": ordinary, // an invisible Korean letter
		"Ma\u115Fya": ordinary,
		"ɑnna":       ordinary, // a phonetic a
		"ǀan":        ordinary,
		"ʻokina":     ordinary,
		"--":         some,
		"' .":        some,
	} {
		if _, ok := CheckName(name); !ok {
			t.Errorf("%q does not get as far as this check", name)
		}
		if got := newNameProblem(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}

// REQ-004-AC16
func TestNamesThatLookTheSameAreFound(t *testing.T) {
	for _, pair := range [][2]string{
		{"Maya", "Mаyа"}, {"Maya", "МАУА"}, {"Maya", "ΜΑΥΑ"}, {"Maya", "m.a y-a"}, {"Maya1", "Mayal"},
		{"Ian", "lan"}, {"Ian", "1an"}, {"Ian", "ian."}, {"Ian", "ıan"}, {"Lia", "lia."}, {"BILL", "BlLL"},
		{"Bob0", "BobO"}, {"Bob0", "bobo"}, {"Otto", "0tt0"}, {"Oskar", "оѕкаr"}, {"Sample Gita", "SampleGita"},
		{"Anton", "аntоn"}, {"noon", "ոօօո"}, {"José", "JОSÉ"}, {"Вова", "BOBA"}, {"Zoë", "zoё"},
		{"Νίκος", "Νίκοσ"}, {"Вова", "\u1C80ова"}, {"Đan", "Ðan"}, {"Ian", "Ɩan"}, {"Əli", "Әli"},
	} {
		if !looksAlike(pair[0], pair[1]) || !looksAlike(pair[1], pair[0]) {
			t.Errorf("%q and %q look different", pair[0], pair[1])
		}
	}
	for _, pair := range [][2]string{
		{"Maya", "Mara"}, {"Jose", "José"}, {"Maya420863", "Maya445912"}, {"Lia", "Ila"}, {"Mia", "Mla"},
		{"Анна", "Инна"}, {"Player 1", "Player 7"}, {"田中", "中田"},
	} {
		if looksAlike(pair[0], pair[1]) {
			t.Errorf("%q and %q look the same", pair[0], pair[1])
		}
	}
	for r := range capitalLooks {
		if l := capitalLooks[r]; l == 0 || l > 0x24F && l != 'ə' {
			t.Errorf("%q looks like %q", r, l)
		}
	}
	for r := range smallLooks {
		if l := smallLooks[r]; l == 0 || l > 0x24F && l != 'ə' {
			t.Errorf("%q looks like %q", r, l)
		}
	}
}

// REQ-004-AC15, AC16: only new names are refused, and a look-alike that signs
// up at the same moment is caught before it is created.
func TestLookAlikeNamesCannotSignUp(t *testing.T) {
	ts := newGameServer(t)
	b := newBrowser(t, ts)
	newBrowser(t, ts).play("Ilya")
	b.wantCode(400, "invalid_name", "POST", "/api/players", login("Ilyа"))
	b.wantCode(400, "invalid_name", "POST", "/api/players", login("..."))
	b.wantCode(409, "name_too_similar", "POST", "/api/players", login("llya"))
	b.wantCode(409, "name_too_similar", "POST", "/api/players", login("Il ya"))
	b.wantCode(409, "name_taken", "POST", "/api/players", login("ilYA"))

	// Someone who had such a name before still signs in.
	b.want(201, "POST", "/api/players", login("Old"))
	ts.store.set("Old", func(p *store.Player) { p.Name = "Ilyа" })
	b.want(200, "POST", "/api/session", login("Ilyа"))

	// PostgreSQL takes these two for different names.
	b.want(201, "POST", "/api/players", login("Νίκος"))
	b.wantCode(409, "name_too_similar", "POST", "/api/players", login("Νίκοσ"))

	created := false
	ts.store.onCount = func() { // runs once before the password work and once after
		if !created {
			created = true
			if _, err := ts.store.CreatePlayer(context.Background(), "Sofia", "x"); err != nil {
				t.Error(err)
			}
		}
	}
	b.wantCode(409, "name_too_similar", "POST", "/api/players", login("S0fia"))
}
