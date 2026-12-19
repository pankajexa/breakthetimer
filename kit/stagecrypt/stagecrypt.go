// Package stagecrypt seals and opens the challenge's locked stages.
//
// A locked stage is a JSON file (challenge/<stage>.enc) holding a bundle of
// files encrypted with AES-256-GCM. The key is derived from the answer to an
// earlier stage with PBKDF2-SHA256, so the answer is the only way in: no key
// for any stage is stored anywhere.
package stagecrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Parameters for new stage files.
const (
	KDF         = "pbkdf2-sha256"
	DefaultIter = 600_000
	aadPrefix   = "break-the-timer/"
)

// ErrWrongAnswer means the answer did not open the stage.
var ErrWrongAnswer = errors.New("that answer does not open this stage")

// File is the on-disk format of a locked stage.
type File struct {
	V     int    `json:"v"`
	Stage string `json:"stage"`
	Needs string `json:"needs"` // which answer opens it, e.g. "stage 1"
	KDF   string `json:"kdf"`
	Iter  int    `json:"iter"`
	Salt  []byte `json:"salt"`
	Nonce []byte `json:"nonce"`
	CT    []byte `json:"ct"`
}

// Path returns where the locked file for stage lives, relative to root.
func Path(root, stage string) string {
	return filepath.Join(root, "challenge", stage+".enc")
}

// Dir returns where an unlocked stage's files go, relative to root.
func Dir(root, stage string) string {
	return filepath.Join(root, "challenge", stage)
}

// Normalize trims whitespace around an answer.
func Normalize(answer string) string { return strings.TrimSpace(answer) }

// Load reads a locked stage file.
func Load(path string) (File, error) {
	var f File
	raw, err := os.ReadFile(path)
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return f, fmt.Errorf("corrupt stage file %s: %w", path, err)
	}
	if f.KDF != KDF || f.Iter < 1 {
		return f, fmt.Errorf("unsupported stage file %s (kdf=%q)", path, f.KDF)
	}
	return f, nil
}

func aeadFor(answer string, salt []byte, iter int) (cipher.AEAD, error) {
	key, err := pbkdf2.Key(sha256.New, Normalize(answer), salt, iter, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Open decrypts the stage with answer and returns its files.
func (f File) Open(answer string) (map[string]string, error) {
	aead, err := aeadFor(answer, f.Salt, f.Iter)
	if err != nil {
		return nil, err
	}
	pt, err := aead.Open(nil, f.Nonce, f.CT, []byte(aadPrefix+f.Stage))
	if err != nil {
		return nil, ErrWrongAnswer
	}
	var b struct {
		Files map[string]string `json:"files"`
	}
	if err := json.Unmarshal(pt, &b); err != nil {
		return nil, fmt.Errorf("corrupt bundle: %w", err)
	}
	return b.Files, nil
}

// Seal encrypts files as stage, opened by answer. needs describes which
// answer that is (shown to candidates when they get it wrong).
func Seal(stage, needs, answer string, files map[string]string) ([]byte, error) {
	salt := make([]byte, 16)
	nonce := make([]byte, 12)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	aead, err := aeadFor(answer, salt, DefaultIter)
	if err != nil {
		return nil, err
	}
	pt, err := json.Marshal(struct {
		Files map[string]string `json:"files"`
	}{files})
	if err != nil {
		return nil, err
	}
	f := File{
		V: 1, Stage: stage, Needs: needs, KDF: KDF, Iter: DefaultIter,
		Salt: salt, Nonce: nonce,
		CT: aead.Seal(nil, nonce, pt, []byte(aadPrefix+stage)),
	}
	out, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// WriteFiles writes files under dir and returns their paths, sorted. It
// refuses any path that would land outside dir.
func WriteFiles(dir string, files map[string]string) ([]string, error) {
	names := make([]string, 0, len(files))
	for p := range files {
		if !filepath.IsLocal(p) {
			return nil, fmt.Errorf("refusing to write outside %s: %q", dir, p)
		}
		names = append(names, p)
	}
	sort.Strings(names)
	var written []string
	for _, p := range names {
		dst := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return written, err
		}
		if err := os.WriteFile(dst, []byte(files[p]), 0o644); err != nil {
			return written, err
		}
		written = append(written, dst)
	}
	return written, nil
}
