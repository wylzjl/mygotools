// Package mygotools provides utility functions for working with data files.
package mygotools

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func OpenFile(filename string) (*os.File, error) {
	fmt.Println("Opening", filename)
	return os.Open(filename)
}

func CloseFile(file *os.File) {
	fmt.Println("Closing file")
	file.Close()
}

// GetFloats reads a file containing float numbers (one per line) and returns a slice of float64 values.
func GetFloats(filename string) ([]float64, error) {
	var numbers []float64
	// file, err := os.Open(filename)
	file, err := OpenFile(filename)
	if err != nil {
		return numbers, err
	}
	defer CloseFile(file)
	var floats []float64
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		f, err := strconv.ParseFloat(scanner.Text(), 64)
		if err != nil {
			return numbers, err
		}
		floats = append(floats, f)
	}
	// err = file.Close()
	// CloseFile(file)
	if err != nil {
		return floats, err
	}
	if scanner.Err() != nil {
		return floats, err
	}
	return floats, err
}

// GetStrings reads a file containing strings (one per line) and returns a slice of strings values.
func GetStrings(filename string) ([]string, error) {
	var strs []string
	// file, err := os.Open(filename)
	file, err := OpenFile(filename)
	if err != nil {
		return strs, err
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		f := scanner.Text()
		if err != nil {
			return strs, err
		}
		strs = append(strs, f)
	}

	// err = file.Close()
	CloseFile(file)
	if err != nil {
		return strs, err
	}
	if scanner.Err() != nil {
		return strs, err
	}

	return strs, err
}
