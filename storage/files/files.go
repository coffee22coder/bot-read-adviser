package files

import (
	"bot-read-adviser/lib/e"
	"bot-read-adviser/storage"
	"encoding/gob"
	"errors"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
)

type Storage struct {
	basePath string
}

const defaultPermission = 0774

func New(basePath string) Storage {
	return Storage{basePath: basePath}
}

func (s *Storage) Save(page *storage.Page) error {
	fPath := filepath.Join(s.basePath, page.UserName)
	if err := os.MkdirAll(fPath, defaultPermission); err != nil {
		return e.Wrap("failed save", err)
	}

	fname, err := fileName(page)
	if err != nil {
		return err
	}

	fPath = filepath.Join(fPath, fname)

	file, err := os.Create(fPath)
	if err != nil {
		return err
	}

	defer file.Close()

	if err := gob.NewEncoder(file).Encode(page); err != nil {
		return err
	}

	return nil

}

func (s *Storage) PickRandom(userName string) (*storage.Page, error) {
	dPath := filepath.Join(s.basePath, userName)

	items, err := os.ReadDir(dPath)
	if err != nil {
		return nil, err
	}
	files := make([]os.DirEntry, 0, len(items))

	for _, item := range items {
		if item.IsDir() {
			continue
		}
		files = append(files, item)
	}

	if len(files) == 0 {
		return nil, storage.ErrNoSavedPages
	}

	randIdx := rand.Intn(len(files))

	fPath := filepath.Join(dPath, files[randIdx].Name())

	file, err := os.Open(fPath)
	if err != nil {
		return nil, err
	}

	defer file.Close()
	var page *storage.Page
	err = gob.NewDecoder(file).Decode(&page)
	if err != nil {
		return nil, err
	}

	return page, nil
}

func (s *Storage) Remove(page *storage.Page) error {
	fPath := filepath.Join(s.basePath, page.UserName)

	fname, err := fileName(page)
	if err != nil {
		return err
	}

	fPath = filepath.Join(fPath, fname)

	err = os.Remove(fPath)
	if err != nil {
		return err
	}

	return nil
}

func (s *Storage) IsExist(page *storage.Page) (bool, error) {
	fPath := filepath.Join(s.basePath, page.UserName)

	fname, err := fileName(page)
	if err != nil {
		return false, err
	}

	fPath = filepath.Join(fPath, fname)

	_, err = os.Stat(fPath)

	isNotExist := errors.Is(err, fs.ErrNotExist)
	if isNotExist {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

func fileName(p *storage.Page) (string, error) {
	return p.Hash()
}
