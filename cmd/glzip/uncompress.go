// SPDX-FileCopyrightText: 2024 Shun Sakai
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package main

import (
	"bufio"
	"io"
	"os"
	"strings"

	"github.com/sorairolake/lzip-go"
)

func uncompress(file string, output *os.File, opt options) error {
	// All the output must have been written before the input file is removed.
	if err := uncompressFile(file, output, opt); err != nil {
		return err
	}

	if !opt.keep {
		return os.Remove(file)
	}

	return nil
}

// uncompressedName returns the name of the output file for the given input
// file. Like lzip, ".out" is appended if the input file has no ".lz" extension,
// so that the output file never overwrites the input file.
func uncompressedName(file string) string {
	if name, ok := strings.CutSuffix(file, ".lz"); ok {
		return name
	}

	return file + ".out"
}

func uncompressFile(file string, output *os.File, opt options) (err error) {
	input, err := os.Open(file)
	if err != nil {
		return err
	}

	defer func() {
		e := input.Close()
		if e != nil {
			err = e
		}
	}()

	bufReader := bufio.NewReader(input)

	reader, err := lzip.NewReader(bufReader)
	if err != nil {
		return err
	}

	if !opt.stdout {
		output, err = os.Create(uncompressedName(file))
		if err != nil {
			return err
		}

		defer func() {
			e := output.Close()
			if e != nil {
				err = e
			}
		}()
	}

	_, err = io.Copy(output, reader)

	return err
}
