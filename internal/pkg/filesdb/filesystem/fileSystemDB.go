// Copyright (C) 2022 Check Point Software Technologies Ltd. All rights reserved.

// Licensed under the Apache License, Version 2.0 (the "License");
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package filesystem

import (
	"context"
	"crypto/rand"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"openappsec.io/errors"
	"openappsec.io/log"
	"openappsec.io/smartsync-shared-files/internal/models"
)

const (
	fsBaseConfig = "filesystem_db"
	fsConfigRoot = fsBaseConfig + ".root"
	fsConfigTTL  = fsBaseConfig + ".ttl"
)

// Adapter for filesystem ops on local drive
type Adapter struct {
	root   *os.Root
	mu     sync.Mutex
	timers map[string]*time.Timer
	ttl    time.Duration
}

// Configuration service interface for fetching config
type Configuration interface {
	GetDuration(key string) (time.Duration, error)
	GetString(key string) (string, error)
}

// NewAdapter creates new adapter
func NewAdapter(conf Configuration) (*Adapter, error) {
	root, err := conf.GetString(fsConfigRoot)
	if err != nil {
		return &Adapter{}, err
	}
	ttl, err := conf.GetDuration(fsConfigTTL)
	if err != nil {
		return &Adapter{}, err
	}
	if ttl <= 0 {
		return nil, errors.New("filesystem_db.ttl must be positive")
	}
	// Require the configured volume to be mounted and writable. Never create
	// a missing data root on the container filesystem.
	probe, err := os.CreateTemp(root, stagingPrefix+"*")
	if err != nil {
		return nil, err
	}
	closeErr := probe.Close()
	if err := os.Remove(probe.Name()); err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	a := &Adapter{root: dir, ttl: ttl, timers: make(map[string]*time.Timer)}
	// Snapshot existing keys before accepting requests. A later write resets
	// its own timer, even when it replaces a file found during startup.
	files, err := a.GetFilesList(context.Background(), "")
	if err != nil {
		dir.Close()
		return nil, err
	}
	a.mu.Lock()
	for _, file := range files {
		if models.IsTempFile(file.Path) {
			a.schedule(file.Path, true)
		}
	}
	a.mu.Unlock()
	return a, nil
}

const stagingPrefix = ".smartsync-write-"

func validKey(key string) bool {
	return key != "." && fs.ValidPath(key) && !strings.HasPrefix(path.Base(key), stagingPrefix)
}

// GetFilesList matches a literal key prefix, including partial filenames.
func (a *Adapter) GetFilesList(ctx context.Context, prefix string) ([]models.FileMetadata, error) {
	if prefix != "" && !validKey(strings.TrimSuffix(prefix, "/")) {
		return nil, fs.ErrInvalid
	}
	return listFiles(ctx, a.root.FS(), prefix)
}

func listFiles(ctx context.Context, root fs.FS, prefix string) ([]models.FileMetadata, error) {
	start := path.Dir(prefix)
	var files []models.FileMetadata
	err := fs.WalkDir(root, start, func(key string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// WalkDir starts at the prefix's parent. A child directory whose
		// name does not start with the prefix cannot contain a match.
		// Avoid reading every historical window on each remote-state poll.
		if d.IsDir() && key != start && !strings.HasPrefix(key, prefix) {
			return fs.SkipDir
		}
		if !d.Type().IsRegular() || !strings.HasPrefix(key, prefix) || !validKey(key) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		files = append(files, models.FileMetadata{Path: key, LastModified: info.ModTime()})
		return nil
	})
	return files, err
}

// GetFile reads a complete published value relative to the configured root.
func (a *Adapter) GetFile(ctx context.Context, key string) ([]byte, error) {
	if !validKey(key) {
		return nil, fs.ErrInvalid
	}
	data, err := a.root.ReadFile(key)
	if os.IsNotExist(err) {
		return nil, errors.Wrap(err, "file not found").SetClass(errors.ClassNotFound)
	}
	return data, err
}

// PutFile publishes by same-directory rename so readers never see a partial write.
func (a *Adapter) PutFile(ctx context.Context, key string, content []byte, isTemp bool) error {
	if !validKey(key) {
		return fs.ErrInvalid
	}
	dir := path.Dir(key)
	if err := a.root.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp := filepath.Join(dir, stagingPrefix+rand.Text())
	f, err := a.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer a.root.Remove(tmp)
	_, writeErr := f.Write(content)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.root.Rename(tmp, key); err != nil {
		return err
	}
	a.schedule(key, isTemp)
	return nil
}

// Caller holds mu. A stopped timer may already be waiting for the lock.
func (a *Adapter) schedule(key string, temporary bool) {
	if old := a.timers[key]; old != nil {
		old.Stop()
		delete(a.timers, key)
	}
	if temporary {
		var timer *time.Timer
		timer = time.AfterFunc(a.ttl, func() {
			a.mu.Lock()
			defer a.mu.Unlock()
			if a.timers[key] != timer {
				return
			}
			delete(a.timers, key)
			if err := a.root.Remove(key); err != nil && !os.IsNotExist(err) {
				log.Warnf("failed to remove expired file: %v", err)
			}
		})
		a.timers[key] = timer
	}
}
