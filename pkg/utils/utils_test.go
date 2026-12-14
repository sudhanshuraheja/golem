package utils

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func archive(t *testing.T, entries map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.tar.gz")
	file, err := os.Create(path)
	Test().Nil(t, err)
	gz := gzip.NewWriter(file)
	w := tar.NewWriter(gz)
	for name, body := range entries {
		Test().Nil(t, w.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg}))
		_, err := w.Write([]byte(body))
		Test().Nil(t, err)
	}
	Test().Nil(t, w.Close())
	Test().Nil(t, gz.Close())
	Test().Nil(t, file.Close())
	return path
}

func TestUntarGunzip(t *testing.T) {
	dest := t.TempDir()
	Test().Nil(t, Zip().UntarGunzip(archive(t, map[string]string{"repo/scripts/a.sh": "echo a"}), dest))
	body, err := os.ReadFile(filepath.Join(dest, "repo/scripts/a.sh"))
	Test().Nil(t, err)
	Test().Equals(t, "echo a", string(body))
}

func TestUntarGunzipRefusesEscape(t *testing.T) {
	root := t.TempDir()
	dest := filepath.Join(root, "dest")
	err := Zip().UntarGunzip(archive(t, map[string]string{"../evil": "x"}), dest)
	if err == nil {
		t.Fatal("expected an error")
	}
	_, err = os.Stat(filepath.Join(root, "evil"))
	Test().Equals(t, true, os.IsNotExist(err))
}

func TestIDsAndRandom(t *testing.T) {
	Test().Equals(t, 36, len(UUID().Get()))
	Test().Equals(t, 8, len(UUID().GetShort()))
	b, err := Crypto().RandomNumberGenerator(32)
	Test().Nil(t, err)
	Test().Equals(t, 32, len(b))
}
