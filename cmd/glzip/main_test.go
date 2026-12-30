// SPDX-FileCopyrightText: 2024 Shun Sakai
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/google/go-cmdtest"
	"github.com/sorairolake/lzip-go"
)

var testFiles = []string{
	"foo.txt",
	"fox.lz",
	"fox_bm.lz",
	"fox_das46.lz",
	"fox_de20.lz",
	"fox_s11.lz",
	"fox_v2.lz",
}

func copyFile(srcFile, dstFile string) error {
	src, err := os.Open(srcFile)
	if err != nil {
		return err
	}

	defer func() {
		e := src.Close()
		if e != nil {
			err = e
		}
	}()

	dst, err := os.Create(dstFile)
	if err != nil {
		return err
	}

	defer func() {
		e := dst.Close()
		if e != nil {
			err = e
		}
	}()

	_, err = io.Copy(dst, src)
	if err != nil {
		return err
	}

	return nil
}

// TestCompressWriteError checks that the input file is not removed if the
// compressed data could not be written.
func TestCompressWriteError(t *testing.T) {
	t.Parallel()

	const fullDevice = "/dev/full"
	if _, err := os.Stat(fullDevice); err != nil {
		t.Skipf("%s is not available", fullDevice)
	}

	file := filepath.Join(t.TempDir(), "foo.txt")
	if err := copyFile("testdata/foo.txt", file); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(fullDevice, file+".lz"); err != nil {
		t.Fatal(err)
	}

	err := compress(file, os.Stdout, options{dictionarySize: lzip.DefaultDictSize})
	if err == nil {
		t.Fatal("unexpected success")
	}

	if _, err := os.Stat(file); err != nil {
		t.Errorf("input file must be kept: %v", err)
	}
}

func TestCLI(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.SkipNow()
	}

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := exec.Command("go", "build").Run(); err != nil {
		t.Fatal(err)
	}

	defer func() {
		err := os.Remove("glzip")
		if err != nil {
			t.Fatal(err)
		}
	}()

	ts, err := cmdtest.Read("testdata")
	if err != nil {
		t.Fatal(err)
	}

	ts.Setup = func(rootDir string) error {
		for _, testFile := range testFiles {
			err := copyFile(
				filepath.Join(wd, "testdata", testFile),
				filepath.Join(rootDir, testFile),
			)
			if err != nil {
				return err
			}
		}

		// A compressed file without the ".lz" extension.
		return copyFile(filepath.Join(wd, "testdata", "fox.lz"), filepath.Join(rootDir, "fox"))
	}
	ts.Commands["glzip"] = cmdtest.Program("glzip")
	ts.Run(t, false)
}
