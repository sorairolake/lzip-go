// SPDX-FileCopyrightText: 2024 Shun Sakai
//
// SPDX-License-Identifier: Apache-2.0 OR MIT

package main

import (
	"bufio"
	"io"
	"os"

	"github.com/sorairolake/lzip-go"
)

func compress(file string, output *os.File, opt options) error {
	// All the output must have been written before the input file is removed.
	if err := compressFile(file, output, opt); err != nil {
		return err
	}

	if !opt.keep {
		return os.Remove(file)
	}

	return nil
}

func compressFile(file string, output *os.File, opt options) (err error) {
	// Check the input before creating the output file, otherwise an existing
	// output file is truncated even if there is nothing to compress.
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

	writerOpt := &lzip.WriterOptions{DictSize: uint32(opt.dictionarySize)}
	if err := writerOpt.Verify(); err != nil {
		return err
	}

	if !opt.stdout {
		output, err = os.Create(file + ".lz")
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

	bufWriter := bufio.NewWriter(output)

	defer func() {
		e := bufWriter.Flush()
		if e != nil {
			err = e
		}
	}()

	writer, err := lzip.NewWriterOptions(bufWriter, writerOpt)
	if err != nil {
		return err
	}

	defer func() {
		e := writer.Close()
		if e != nil {
			err = e
		}
	}()

	_, err = io.Copy(writer, input)

	return err
}
