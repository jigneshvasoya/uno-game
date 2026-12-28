// Package password holds the password rules and stores passwords as Argon2id
// hashes (ADR-009; DES-005, Password rules). It also checks the bcrypt hashes
// of PINs from before passwords, which their players still sign in with once.
package password

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"math/big"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/text/unicode/norm"
)

// Shortest passwords, in characters (REQ-004-AC7).
const (
	MinPlayer = 8
	MinAdmin  = 12
)

// Argon2id settings from ADR-009.
const (
	memoryKiB = 19 * 1024
	passes    = 2
	threads   = 1
	saltBytes = 16
	keyBytes  = 32
)

// At most maxChecks hashes run at once, so that a burst of sign-ins cannot
// use up the memory. Others wait up to maxWait for their turn.
const (
	maxChecks = 4
	maxWait   = 5 * time.Second
)

// ErrBusy means that too many passwords are being checked already.
var ErrBusy = errors.New("password: too many checks at once")

var errFormat = errors.New("password: unknown hash format")

var slots = make(chan struct{}, maxChecks)

// Hashes run in the foreground of a request, so tests can wait for less.
var waitLimit = maxWait

func acquire(ctx context.Context) error {
	t := time.NewTimer(waitLimit)
	defer t.Stop()
	select {
	case slots <- struct{}{}:
		return nil
	case <-t.C:
		return ErrBusy
	case <-ctx.Done():
		return ctx.Err()
	}
}

func release() { <-slots }

// normal gives text typed on different devices the same bytes.
func normal(pw string) string { return norm.NFC.String(pw) }

// Hash returns the Argon2id hash of pw in its standard encoded form.
func Hash(ctx context.Context, pw string) (string, error) {
	if err := acquire(ctx); err != nil {
		return "", err
	}
	defer release()
	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(normal(pw)), salt, passes, memoryKiB, threads, keyBytes)
	return prefix() + b64(salt) + "$" + b64(key), nil
}

func prefix() string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$", argon2.Version, memoryKiB, passes, threads)
}

func b64(b []byte) string { return base64.RawStdEncoding.EncodeToString(b) }

// Check reports whether pw matches hash, an Argon2id hash or the bcrypt hash
// of an old PIN.
func Check(ctx context.Context, hash, pw string) (bool, error) {
	if err := acquire(ctx); err != nil {
		return false, err
	}
	defer release()
	if strings.HasPrefix(hash, "$2") {
		err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw))
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false, nil
		}
		return err == nil, err
	}
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errFormat
	}
	var version int
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errFormat
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil || t == 0 || p == 0 {
		return false, errFormat
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, errFormat
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) != keyBytes {
		return false, errFormat
	}
	got := argon2.IDKey([]byte(normal(pw)), salt, t, m, p, keyBytes)
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

// Outdated reports whether hash was made with other settings than Hash uses
// now, so that it should be made again at the next right sign-in (ADR-009).
func Outdated(hash string) bool { return !strings.HasPrefix(hash, prefix()) }

// Problem returns why pw cannot be chosen by the player called name, or ""
// when it can (REQ-004-AC7).
func Problem(pw, name string, admin bool) string {
	least := MinPlayer
	if admin {
		least = MinAdmin
	}
	pw = normal(pw)
	switch {
	case !utf8.ValidString(pw):
		return "That password can't be read. Choose another."
	case utf8.RuneCountInString(pw) < least:
		return fmt.Sprintf("Use at least %d characters.", least)
	case strings.EqualFold(pw, normal(name)):
		return "Your password can't be your name."
	case isCommon(pw):
		return "That password is too common. Choose another."
	}
	return ""
}

//go:embed common.txt.gz
var commonFile []byte

var common = sync.OnceValue(func() map[string]struct{} {
	r, err := gzip.NewReader(bytes.NewReader(commonFile))
	if err != nil {
		panic("password: common list: " + err.Error()) // built in, so a test finds it
	}
	data, err := io.ReadAll(r)
	if err != nil {
		panic("password: common list: " + err.Error())
	}
	lines := strings.Fields(string(data))
	set := make(map[string]struct{}, len(lines))
	for _, l := range lines {
		set[l] = struct{}{}
	}
	return set
})

func isCommon(pw string) bool {
	_, ok := common()[strings.ToLower(pw)]
	return ok
}

//go:embed words.txt
var wordFile string

var words = sync.OnceValue(func() []string { return strings.Fields(wordFile) })

// Temporary returns a random password of four words, for an admin to hand to
// a player (DES-006, Interfaces).
func Temporary() (string, error) {
	list := words()
	pick := make([]string, 4)
	for i := range pick {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(list))))
		if err != nil {
			return "", err
		}
		pick[i] = list[n.Int64()]
	}
	return strings.Join(pick, "-"), nil
}
