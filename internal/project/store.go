package project

import (
	"errors"
	"path/filepath"
)

var ErrOutsideRoot = errors.New("path is outside the project root")

type Store struct {
	Root string
}

func NewStore(root string) Store {
	return Store{Root: root}
}

func (s Store) ListFiles() ([]string, error) {
	return ListFiles(s.Root)
}

func (s Store) ReadFile(path string) (string, error) {
	return ReadFile(s.Root, path)
}

func (s Store) WriteFile(path, content string) error {
	return WriteFile(s.Root, path, content)
}

func (s Store) RelativePath(path string) (string, error) {
	root, err := filepath.Abs(s.Root)
	if err != nil {
		return "", err
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	relativePath, err := filepath.Rel(root, absolutePath)
	if err != nil {
		return "", err
	}

	if !filepath.IsLocal(relativePath) {
		return "", ErrOutsideRoot
	}

	return filepath.ToSlash(relativePath), nil
}
