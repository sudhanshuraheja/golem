// Package utils holds the few helpers golem needs.
package utils

import (
	"archive/tar"
	"compress/gzip"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type UUIDs struct{}

func UUID() UUIDs { return UUIDs{} }

func (UUIDs) Get() string      { return uuid.NewString() }
func (UUIDs) GetShort() string { return uuid.NewString()[:8] }

type Cryptos struct{}

func Crypto() Cryptos { return Cryptos{} }

// RandomNumberGenerator returns size random bytes.
func (Cryptos) RandomNumberGenerator(size int) ([]byte, error) {
	b := make([]byte, size)
	_, err := rand.Read(b)
	return b, err
}

type Zips struct{}

func Zip() Zips { return Zips{} }

// UntarGunzip unpacks a .tar.gz into dest. It refuses names that would land outside dest and
// skips links, so an archive cannot write anywhere else.
func (Zips) UntarGunzip(src, dest string) error {
	file, err := os.Open(src)
	if err != nil {
		return err
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gz.Close()

	reader := tar.NewReader(gz)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if header.Typeflag != tar.TypeDir && header.Typeflag != tar.TypeReg {
			continue
		}
		if !filepath.IsLocal(header.Name) {
			return fmt.Errorf("unsafe path in archive: %q", header.Name)
		}
		target := filepath.Join(dest, header.Name)
		if header.Typeflag == tar.TypeDir {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := writeFile(target, reader, os.FileMode(header.Mode).Perm()); err != nil {
			return err
		}
	}
}

func writeFile(path string, from io.Reader, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, from); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
