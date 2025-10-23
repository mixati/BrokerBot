package files

import (
	"encoding/gob"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"

	"tg_bot/lib/e"
	"tg_bot/storage"
)

type Storage struct {
	basePath string
}

const defaultPerm = 0774

func New(basePath string) Storage {
	return Storage{basePath: basePath}
}

func (s Storage) Save(page *storage.Page) error {
	fPath := filepath.Join(s.basePath, page.UserName)

	err := os.MkdirAll(fPath, defaultPerm)
	if err != nil {
		return e.Wrap("Can't make dir for user during Save", err)
	}

	fName, err := fileName(page)
	if err != nil {
		return e.Wrap("Can't make fileName during Save", err)
	}

	fPath = filepath.Join(fPath, fName)

	f, err := os.Create(fPath)
	if err != nil {
		return e.Wrap("Can't create file during Save", err)
	}
	defer func() { _ = f.Close() }()

	err = gob.NewEncoder(f).Encode(page)
	if err != nil {
		return e.Wrap("Can't encode during Save", err)
	}

	return nil
}

func (s Storage) Remove(p *storage.Page) error {
	fName, err := fileName(p)
	if err != nil {
		return e.Wrap("Can't remove file", err)
	}

	path := filepath.Join(s.basePath, p.UserName, fName)

	err = os.Remove(path)
	if err != nil {
		msg := fmt.Sprintf("Can't remove file %s", path)
		return e.Wrap(msg, err)
	}

	return nil
}

func (s Storage) IsExists(p *storage.Page) (bool, error) {
	fName, err := fileName(p)
	if err != nil {
		return false, e.Wrap("Can't check is file exists", err)
	}

	path := filepath.Join(s.basePath, p.UserName, fName)

	switch _, err = os.Stat(path); {
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	case err != nil:
		msg := fmt.Sprintf("Can't check is file exist s %s", path)
		return false, e.Wrap(msg, err)
	}

	return true, nil
}

func (s Storage) PickRandom(userName string) (*storage.Page, error) {
	path := filepath.Join(s.basePath, userName)

	files, err := os.ReadDir(path)
	if err != nil {
		return nil, e.Wrap("Can't read dir during picking page", err)
	}

	if len(files) == 0 {
		return nil, storage.ErrNoSavedPages
	}

	// rand.Seed(time.Now().UnixNano())
	n := rand.Intn(len(files))
	f := files[n]

	return s.decodePage(filepath.Join(path, f.Name()))
}

func (s Storage) decodePage(filepath string) (*storage.Page, error) {
	f, err := os.Open(filepath)
	if err != nil {
		return nil, e.Wrap("Can't open file during decode", err)
	}

	defer func() { _ = f.Close() }()

	var p storage.Page

	err = gob.NewDecoder(f).Decode(&p)
	if err != nil {
		return nil, e.Wrap("Can't decode page ", err)
	}

	return &p, nil
}

func fileName(p *storage.Page) (string, error) {
	return p.Hash()
}
