package server

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// CheckName trims a name and checks it: 1 to 20 characters, letters,
// digits, spaces and simple punctuation, no control characters.
func CheckName(name string) (string, bool) {
	name = strings.Join(strings.Fields(name), " ")
	n := utf8.RuneCountInString(name)
	if n == 0 || n > maxNameRunes {
		return "", false
	}
	for _, r := range name {
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || strings.ContainsRune("-_.'", r)) {
			return "", false
		}
	}
	return name, true
}

// newNameProblem returns why a name that passed CheckName is refused for a new
// player, or "" (REQ-004-AC15). Players from before these rules keep theirs.
func newNameProblem(name string) string {
	ordinary := norm.NFKC.IsNormalString(name)
	var scripts []string
	some := false
	for _, r := range name {
		switch {
		case unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r):
			ordinary = false
		case unicode.IsLetter(r):
			some = true
			script := scriptOf(r)
			if script == "" || script == "Latin" && !ordinaryLatin(r) {
				ordinary = false
			} else if !slices.Contains(scripts, script) {
				scripts = append(scripts, script)
			}
		case unicode.IsDigit(r):
			some = true
			if r > '9' {
				ordinary = false
			}
		}
	}
	switch {
	case !ordinary:
		return "Use ordinary letters and the digits 0 to 9 in your name."
	case !oneAlphabet(scripts):
		return "Use letters of one alphabet in your name."
	case !some:
		return "Your name needs a letter or a digit."
	}
	return ""
}

// ordinaryLatin reports whether a Latin letter is one of European languages or
// Vietnamese, and not a phonetic sign such as the click ǀ. The Azerbaijani ə
// has its capital among the others.
func ordinaryLatin(r rune) bool {
	return r == 'ə' || r <= 0x24F && (r < 0x1C0 || r > 0x1C3) || r >= 0x1E00 && r <= 0x1EFF
}

// scriptOf returns the script a letter belongs to, or "" for letters that
// belong to none, which are signs such as the turned comma ʻ.
func scriptOf(r rune) string {
	switch r { // Japanese letters that Unicode counts as signs
	case 'ー': // the long vowel, with both kinds of kana
		return "Katakana"
	case '〆': // in surnames
		return "Han"
	}
	for name, letters := range unicode.Scripts {
		if unicode.Is(letters, r) {
			if name == "Common" || name == "Inherited" {
				return ""
			}
			return name
		}
	}
	return ""
}

// oneAlphabet reports whether the scripts are normally written together.
func oneAlphabet(scripts []string) bool {
	if len(scripts) <= 1 {
		return true
	}
	for _, set := range [][]string{
		{"Han", "Hiragana", "Katakana"}, // Japanese
		{"Han", "Hangul"},               // Korean
		{"Han", "Bopomofo"},             // Chinese
	} {
		if !slices.ContainsFunc(scripts, func(s string) bool { return !slices.Contains(set, s) }) {
			return true
		}
	}
	return false
}

// Letters that look like a Latin one in common fonts, each above the one it
// looks like: Cyrillic, Greek, Armenian, and Latin ones such as ı and ǀ.
var (
	capitalLooks = looks(
		"АВЕКМНОРСТУХЅІЈԚԜҺӀҮԀЁЇӔӒӦӐӖҪӘ"+"ΑΒΕΖΗΙΚΜΝΟΡΤΥΧϹͿΪΫ"+"ՕՏՍԼ"+"ǀƖÐƉ0",
		"ABEKMHOPCTYXSIJQWHIYDËÏÆÄÖĂĔÇƏ"+"ABEZHIKMNOPTYXCJÏŸ"+"OSUL"+"IIĐĐO")
	smallLooks = looks(
		"аеорсухѕіјԛԝһԁӏүгкпьёїӕӓӧӑӗҫә"+"αβγεηικνορτυχωϲϳϊϋ"+"օոսհցզյլ"+"ıǀǝ",
		"aeopcyxsijqwhdlyrknbëïæäöăĕçə"+"abyenikvoptuxwcjïü"+"onuhgqjl"+"ilə")
)

func looks(from, to string) map[rune]rune {
	f, t := []rune(from), []rune(to)
	m := make(map[rune]rune, len(f))
	for i, r := range f {
		m[r] = t[i]
	}
	return m
}

// looksAlike reports whether two names are easily taken for each other, with
// all letters written as capitals or as they are (REQ-004-AC16).
func looksAlike(a, b string) bool {
	return inCapitals(a) == inCapitals(b) || asWritten(a) == asWritten(b)
}

// inCapitals is what a name looks like in capitals, without spaces and
// punctuation.
func inCapitals(name string) string {
	return mapLetters(name, func(r rune) rune {
		r = unicode.ToUpper(r)
		if l, ok := capitalLooks[r]; ok {
			return l
		}
		return r
	})
}

// asWritten is what a name looks like as it is written. I, l and 1 are the
// same, and so are O, o and 0.
func asWritten(name string) string {
	return mapLetters(name, func(r rune) rune {
		if l, ok := smallLooks[r]; ok {
			r = l
		} else if l, ok := capitalLooks[r]; ok {
			r = l
		}
		if r == 'I' || r == 'l' {
			return '1'
		}
		return unicode.ToLower(r)
	})
}

func mapLetters(name string, f func(rune) rune) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return -1
		}
		return f(r)
	}, name)
}
