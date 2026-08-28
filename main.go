package main

import (
	"bufio"
	"dafpus-bib/core"
	"dafpus-bib/io"
	"dafpus-bib/utils"
	"fmt"
	"os"
	"strings"
	"sync"
)

/* Handler menyimpan segala yang dibutuhkan, dari input, output, dan parser */
type Handler struct {
	input  io.InputService
	parser core.BibParser
	output io.OutputService
}

/* Contructor handler */
func NewHandler() *Handler {
	parser := core.NewParser()
	input := io.NewInputService()
	output := io.NewOutputService()

	err := input.GetError()
	if err != nil {
		utils.PrintFatal(err)
	}

	return &Handler{
		parser: parser,
		input:  input,
		output: output,
	}
}

func main() {
	// Handle sebagai truth source
	handler := NewHandler()

	flag := handler.input.GetFlag()

	switch flag {
	case io.READ_COMMAND:
		handler.readFromCommand()
	case io.READ_FILE:
		handler.readFromFile()
	case io.SHOW_HELP:
		io.ShowHelp()
	}
}

/* Membaca input dari command */
func (h *Handler) readFromCommand() {
	raw := h.input.GetInput()

	fmt.Println("Parsing...")
	bib, err := h.parser.ParseBib(raw)
	if err != nil {
		utils.PrintFatal(err)
	}

	fmt.Println("Parsing berhasil...")
	err = h.output.WriteToFile(bib)
	if err != nil {
		utils.PrintFatal(err)
	}
	fmt.Printf("File berhasil dibuat...\nLokasi file: %s", h.output.GetFilePath())
}

/* Membaca input berupa text file */
func (h *Handler) readFromFile() {
	var wg sync.WaitGroup

	file, err := os.Open(h.input.GetFilename())
	if err != nil {
		utils.PrintFatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	// Loop setiap baris
	line := 0  // melacak baris
	count := 0 // melacak operasi yang berhasil
	for scanner.Scan() {
		var bib core.BibObject
		var err error

		line++
		raw := strings.Trim(scanner.Text(), " ")

		// Skip baris kosong
		if raw == "" {
			continue
		}

		wg.Add(1)
		go func(s string, l, c int) {
			defer wg.Done()
			bib, err = h.parser.ParseBib(s)

			if err != nil {
				fmt.Printf("Error saat parsing dari baris %d: %s\n", l, err.Error())
				return
			}

			err = h.output.WriteToFile(bib)
			if err != nil {
				fmt.Printf("Error saat menyimpan file dari baris %d: %s\n", l, err.Error())
				return
			}
			count++
		}(raw, line, count)
	}

	wg.Wait()

	fmt.Printf("%d file berhasil disimpan...\n", count)
	fmt.Println("\nFile berhasil disimpan: ", h.output.GetPath())

	if scanner.Err() != nil {
		utils.PrintFatal(scanner.Err())
	}
}

/* App Workflow
1. Flags:
	-f : read from file
	-o : output file
	-h : help
*/
