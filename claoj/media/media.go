// Package media stores the pictures of statements and other Markdown, and remembers
// who they are from.
package media

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/storage"
)

// MaxBytes is the size of a picture at most.
const MaxBytes = 2 << 20

// maxName is how much of a picture's own name is kept (user_image.name).
const maxName = 100

// Exts are the pictures a page shows, by what their bytes are. The name never counts.
var Exts = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

// Dir holds the pictures when there is no bucket. It lies next to the problem data.
var Dir = filepath.Join("data", "media")

var (
	ErrTooBig     = errors.New("image must be at most 2 MB")
	ErrNotPicture = errors.New("only PNG, JPEG, GIF or WebP images are allowed")
	// ErrStorage is a bucket that does not take the picture.
	ErrStorage = errors.New("failed to store image")
)

// Check is the ending a picture is stored under, or why it cannot be stored.
func Check(picture io.ReadSeeker) (ext string, err error) {
	size, err := picture.Seek(0, io.SeekEnd)
	if err != nil {
		return "", err
	}
	if size > MaxBytes {
		return "", ErrTooBig
	}
	if _, err := picture.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	head := make([]byte, 512)
	n, err := io.ReadFull(picture, head)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", err
	}
	if _, err := picture.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	ext, ok := Exts[http.DetectContentType(head[:n])]
	if !ok {
		return "", ErrNotPicture
	}
	return ext, nil
}

// Store checks and keeps a picture, and gives its address. remove takes it back.
func Store(ctx context.Context, picture io.ReadSeeker) (url string, remove func(context.Context) error, err error) {
	ext, err := Check(picture)
	if err != nil {
		return "", nil, err
	}
	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return "", nil, err
	}
	name := hex.EncodeToString(random) + ext

	if storage.PublicEnabled() {
		kind := ""
		for mime, e := range Exts {
			if e == ext {
				kind = mime
			}
		}
		key := "media/" + name
		url, err := storage.PutPublic(ctx, key, picture, kind)
		if err != nil {
			return "", nil, errors.Join(ErrStorage, err)
		}
		return url, func(ctx context.Context) error { return storage.Delete(ctx, storage.Public, key) }, nil
	}

	if err := os.MkdirAll(Dir, 0o755); err != nil {
		return "", nil, err
	}
	file := filepath.Join(Dir, name)
	out, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", nil, err
	}
	_, err = io.Copy(out, picture)
	if err = errors.Join(err, out.Close()); err != nil {
		return "", nil, errors.Join(err, os.Remove(file))
	}
	return "/api/media/" + name, func(context.Context) error { return os.Remove(file) }, nil
}

// Record remembers who a picture is from (a judge_profile.id), so they find it among
// their own. The picture is stored already, so a failure only leaves it out of there.
func Record(profileID uint, url, name string) {
	short := []rune(strings.TrimSpace(path.Base(strings.ReplaceAll(strings.ToValidUTF8(name, ""), `\`, "/"))))
	if len(short) > maxName {
		short = short[:maxName]
	}
	if err := db.DB.Create(&models.UserImage{ProfileID: profileID, URL: url, Name: string(short)}).Error; err != nil {
		log.Printf("user image: profile %d: %v", profileID, err)
	}
}

// Forget undoes Record.
func Forget(url string) error {
	return db.DB.Where("url = ?", url).Delete(&models.UserImage{}).Error
}
