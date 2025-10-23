package storage

import (
	"crypto/sha1"
	"errors"
	"fmt"
	"io"

	"tg_bot/lib/e"
)

type Storage interface {
	Save(p *Page) error
	PickRandom(userName string) (*Page, error)
	Remove(p *Page) error
	IsExists(p *Page) (bool, error)
}

type Page struct {
	URL      string
	UserName string
}

var ErrNoSavedPages = errors.New("no saved pages")

func (p Page) Hash() (string, error) {
	h := sha1.New()

	_, err := io.WriteString(h, p.URL)
	if err != nil {
		return "", e.Wrap("Can't calculate Hash for URL", err)
	}
	_, err = io.WriteString(h, p.UserName)
	if err != nil {
		return "", e.Wrap("Can't calculate hash for UserName", err)
	}

	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
