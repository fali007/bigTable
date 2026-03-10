package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type File struct {
	path    string
	content []byte
	size    int64
	mu      sync.RWMutex
}

type FileSystem struct {
	baseDir string
	mu      sync.RWMutex
	files   map[string]*File
}

func NewFileSystem(baseDir string) (*FileSystem, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return &FileSystem{}, err
	}
	return &FileSystem{baseDir: baseDir, files: make(map[string]*File)}, nil
}

func (g *FileSystem) fullPath(name string) string {
	return filepath.Join(g.baseDir + filepath.Clean(name))
}

func (g *FileSystem) Create(name string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	path := g.fullPath(name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	f.Close()
	g.files[name] = &File{path: path}
	return nil
}

func (g *FileSystem) Append(name string, data []byte) error {
	g.mu.Lock()
	gf, ok := g.files[name]
	g.mu.Unlock()

	if !ok {
		return fmt.Errorf("gfs: file %q not found", name)
	}

	gf.mu.Lock()
	defer gf.mu.Unlock()
	f, err := os.OpenFile(gf.path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(data)
	if err != nil {
		return err
	}
	gf.size += int64(len(data))
	return nil
}

func (g *FileSystem) Read(name string) ([]byte, error) {
	g.mu.Lock()
	gf, ok := g.files[name]
	g.mu.Unlock()

	if !ok {
		path := g.fullPath(name)
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("gfs: file %q not found", name)
		}
		return data, nil
	}

	gf.mu.RLock()
	defer gf.mu.RUnlock()
	return os.ReadFile(gf.path)
}

func (g *FileSystem) Delete(name string) error {
	g.mu.Lock()
	gf, ok := g.files[name]
	if ok {
		delete(g.files, name)
	}
	g.mu.Unlock()
	if ok {
		return os.Remove(gf.path)
	}
	return os.Remove(g.fullPath(name))
}

func (g *FileSystem) Write(name string, data []byte) error {
	g.mu.Lock()
	gf, ok := g.files[name]
	if !ok {
		path := g.fullPath(name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			g.mu.Unlock()
			return err
		}
		gf = &File{path: path}
		g.files[name] = gf
	}
	g.mu.Unlock()
	gf.mu.Lock()
	defer gf.mu.Unlock()
	return os.WriteFile(gf.path, data, 0o644)
}

func (g *FileSystem) Exists(name string) bool {
	g.mu.Lock()
	_, ok := g.files[name]
	g.mu.Unlock()
	if ok {
		return true
	}
	_, err := os.Stat(g.fullPath(name))
	return err == nil
}

func (g *FileSystem) Register(name string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, ok := g.files[name]; !ok {
		g.files[name] = &File{path: g.fullPath(name)}
	}
}
