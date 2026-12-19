package filesystem

import (
	"context"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"openappsec.io/errors"
)

type settings string

func (s settings) GetString(string) (string, error)          { return string(s), nil }
func (s settings) GetDuration(string) (time.Duration, error) { return time.Minute, nil }

func TestFileLifecycle(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/sample", []byte("before restart"), 0600); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		store, err := NewAdapter(settings(dir))
		if err != nil {
			t.Fatal(err)
		}
		defer store.root.Close()
		ctx := context.Background()
		put := func(key, value string, temp bool) {
			t.Helper()
			if err := store.PutFile(ctx, key, []byte(value), temp); err != nil {
				t.Fatal(err)
			}
		}
		put("asset/remote/state", "durable", false)
		time.Sleep(40 * time.Second)
		put("sample", "updated", true)
		time.Sleep(30 * time.Second)
		synctest.Wait()
		if got, err := store.GetFile(ctx, "sample"); err != nil || string(got) != "updated" {
			t.Fatalf("replacement = %q, %v", got, err)
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		if _, err := store.GetFile(ctx, "sample"); !errors.IsClass(err, errors.ClassNotFound) {
			t.Fatalf("expiry: %v", err)
		}
		if got, err := store.GetFile(ctx, "asset/remote/state"); err != nil || string(got) != "durable" {
			t.Fatalf("persistent = %q, %v", got, err)
		}
	})
}

func TestLiteralPrefixes(t *testing.T) {
	store, err := NewAdapter(settings(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	defer store.root.Close()
	ctx := context.Background()
	for _, key := range []string{"asset/remote/a[1]", "asset/remote/a1", "other/remote/a1"} {
		if err := store.PutFile(ctx, key, []byte("ok"), false); err != nil {
			t.Fatal(err)
		}
	}
	for prefix, want := range map[string]int{"": 3, "asset/remote/": 2, "asset/remote/a[": 1, "missing/": 0} {
		files, err := store.GetFilesList(ctx, prefix)
		if err != nil || len(files) != want {
			t.Errorf("list %q: got %v, %v", prefix, files, err)
		}
	}
	for _, key := range []string{"", ".", "/absolute", "asset/../other", stagingPrefix + "reserved"} {
		if err := store.PutFile(ctx, key, nil, false); err == nil {
			t.Errorf("accepted invalid key %q", key)
		}
	}
}

func TestMissingVolume(t *testing.T) {
	root := t.TempDir() + "/missing"
	if _, err := NewAdapter(settings(root)); err == nil {
		t.Fatal("missing volume accepted")
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("created a missing volume")
	}
}

func TestPrivateFiles(t *testing.T) {
	dir := t.TempDir()
	store, err := NewAdapter(settings(dir))
	if err != nil {
		t.Fatal(err)
	}
	defer store.root.Close()
	if err := store.PutFile(context.Background(), "tenant/key", []byte("value"), false); err != nil {
		t.Fatal(err)
	}
	for path, mode := range map[string]os.FileMode{"tenant": 0700, "tenant/key": 0600} {
		info, err := store.root.Stat(path)
		if err != nil || info.Mode().Perm() != mode {
			t.Fatalf("unexpected permissions on %s: %v %v", path, info, err)
		}
	}
}
