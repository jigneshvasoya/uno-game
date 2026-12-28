package password

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func TestOnlyTheRightPasswordMatchesItsHash(t *testing.T) {
	ctx := context.Background()
	h, err := Hash(ctx, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("hash %q does not use the settings of ADR-009", h)
	}
	if again, _ := Hash(ctx, "correct horse"); again == h {
		t.Fatal("two hashes of one password are equal: the salt is not random")
	}
	for pw, want := range map[string]bool{"correct horse": true, "Correct horse": false, "": false, "correct horse ": false} {
		if ok, err := Check(ctx, h, pw); err != nil || ok != want {
			t.Errorf("Check(%q) = %v, %v; want %v", pw, ok, err, want)
		}
	}
	// No upper limit: a difference after byte 72 counts, unlike with bcrypt.
	long := strings.Repeat("x", 100)
	h, _ = Hash(ctx, long+"a")
	if ok, _ := Check(ctx, h, long+"b"); ok {
		t.Error("a difference after 100 characters was ignored")
	}
	if Outdated(h) {
		t.Error("a new hash is reported as outdated")
	}
	if !Outdated("$argon2id$v=19$m=4096,t=1,p=1$AAAA$AAAA") {
		t.Error("weaker settings are not reported as outdated")
	}
}

// The same letters typed as one or two code points are the same password.
func TestAccentedPasswordMatchesOnEveryDevice(t *testing.T) {
	h, err := Hash(context.Background(), "caf\u00e9 au lait")
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := Check(context.Background(), h, "cafe\u0301 au lait"); !ok {
		t.Fatal("a combining accent did not match")
	}
}

// REQ-004-AC9: a PIN from before passwords still checks out.
func TestPinFromBeforePasswordsStillMatches(t *testing.T) {
	b, err := bcrypt.GenerateFromPassword([]byte("246810"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := Check(context.Background(), string(b), "246810"); err != nil || !ok {
		t.Fatalf("right PIN: %v, %v", ok, err)
	}
	if ok, err := Check(context.Background(), string(b), "246811"); err != nil || ok {
		t.Fatalf("wrong PIN: %v, %v", ok, err)
	}
}

func TestDamagedHashNeverMatches(t *testing.T) {
	for _, h := range []string{"", "x", "$argon2id$v=19$m=1,t=0,p=1$AAAA$AAAA", "$argon2id$v=1$m=1,t=1,p=1$AAAA$AAAA", "$argon2i$v=19$m=1,t=1,p=1$AAAA$AAAA"} {
		if ok, err := Check(context.Background(), h, "anything"); ok || err == nil {
			t.Errorf("Check with hash %q = %v, %v; want an error", h, ok, err)
		}
	}
}

// REQ-004-AC7
func TestWeakPasswordsAreRefusedWithAReason(t *testing.T) {
	for _, tc := range []struct {
		what     string
		pw, name string
		admin    bool
		want     string
	}{
		{"7 digits are too short", "1234567", "Maya", false, "at least 8"},
		{"7 characters are too short", "zq7 kfp", "Maya", false, "at least 8"},
		{"8 characters with a space are fine", "zq7 kfpw", "Maya", false, ""},
		{"8 accented letters are fine", "äöüßéèñç", "Maya", false, ""}, // characters, not bytes
		{"7 accented letters are too short", "äöüßéèñ", "Maya", false, "at least 8"},
		{"11 characters are too short for an admin", "zq7 kfpw xy", "Maya", true, "at least 12"},
		{"12 characters are fine for an admin", "zq7 kfpw xyz", "Maya", true, ""},
		{"the player's own name is refused", "MAYA the great", "Maya The Great", false, "your name"},
		{"a common password is refused", "password", "Maya", false, "too common"},
		{"a common password with capitals is refused", "PassWord", "Maya", false, "too common"},
		{"unreadable characters are refused", "\xff\xfe\xfd\xfc\xff\xfe\xfd\xfc", "Maya", false, "can't be read"},
	} {
		t.Run(tc.what, func(t *testing.T) {
			got := Problem(tc.pw, tc.name, tc.admin)
			if (tc.want == "") != (got == "") || !strings.Contains(got, tc.want) {
				t.Errorf("Problem(%q, %q, %v) = %q, want %q", tc.pw, tc.name, tc.admin, got, tc.want)
			}
		})
	}
	if n := len(common()); n < 38_000 {
		t.Errorf("only %d common passwords are built in", n)
	}
}

func TestTemporaryPasswordsAreFourRandomWords(t *testing.T) {
	if n := len(words()); n != 2048 {
		t.Fatalf("%d words, want 2048", n)
	}
	a, err := Temporary()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Temporary()
	if a == b || strings.Count(a, "-") != 3 {
		t.Fatalf("temporary passwords %q and %q", a, b)
	}
}

// DES-005, Cost of a check: a check past the limit waits, and gives up in the end.
// REQ-011-AC10: sign-ups and the rest do not wait for each other.
func TestPasswordChecksWaitForAFreeSlot(t *testing.T) {
	waitLimit = 20 * time.Millisecond
	defer func() { waitLimit = maxWait }()
	for range maxChecks {
		slots <- struct{}{}
	}
	_, err := Hash(context.Background(), "anything")
	if _, err := HashSignUp(context.Background(), "anything"); err != nil {
		t.Errorf("a sign-up waited for the sign-ins: %v", err)
	}
	for range maxChecks {
		<-slots
	}
	signUpSlots <- struct{}{}
	if _, err := HashSignUp(context.Background(), "anything"); !errors.Is(err, ErrBusy) {
		t.Errorf("a second sign-up at once: %v, want ErrBusy", err)
	}
	if ok, err := Check(context.Background(), "$2a$04$bad", "x"); ok || errors.Is(err, ErrBusy) {
		t.Errorf("a sign-in waited for the sign-ups: %v", err)
	}
	<-signUpSlots
	if !errors.Is(err, ErrBusy) {
		t.Fatalf("with every slot taken: %v, want ErrBusy", err)
	}
	if _, err := Hash(context.Background(), "anything"); err != nil {
		t.Fatalf("with free slots: %v", err)
	}
}
