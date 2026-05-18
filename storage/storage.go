package storage

import (
	"bot-read-adviser/lib/e"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"io"
)

var ErrNoSavedPages = errors.New("no saved pages")

type IStorage interface {
	Save(p *Page) error
	PickRandom(userName string) (*Page, error)
	Remove(p *Page) error
	IsExist(p *Page) (bool, error)
}

type Page struct {
	URL      string
	UserName string
}

func (p *Page) Hash() (string, error) {
	h := sha1.New()

	if _, err := io.WriteString(h, p.URL); err != nil {
		return "", e.Wrap("failed calc hash", err)
	}

	if _, err := io.WriteString(h, p.UserName); err != nil {
		return "", e.Wrap("failed calc hash", err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
