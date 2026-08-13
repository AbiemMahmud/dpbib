package io

import (
	d_err "dafpus-bib/errors"
	"fmt"
	"os"
)

/* Menyimpan segala sesuatu yang berkaitan dengan input */
type inputService struct {
	flag     Flag
	rawInput string
	filename string
	err      error
}

type InputService interface {
	GetFilename() string
	GetError() error
	GetInput() string
	GetFlag() Flag
}

type Flag int

const (
	READ_COMMAND Flag = iota
	READ_FILE
	SHOW_HELP
	PRINT_RESULT
)

func (i *inputService) parseInput() {
	arg_len := len(os.Args)
	if arg_len < 2 {
		i.err = d_err.INPUT_ERROR
		return
	}

	flag := os.Args[1]
	switch flag {
	case "-f":
		i.flag = READ_FILE
		if arg_len < 3 {
			i.err = d_err.INPUT_ERROR
			return
		}
		i.filename = os.Args[2]
	case "-h":
		i.flag = SHOW_HELP
	default:
		i.flag = READ_COMMAND
		i.rawInput = os.Args[1]
	}
}

func (i *inputService) GetFlag() Flag {
	return i.flag
}

func (i *inputService) GetInput() string {
	return i.rawInput
}

func (i *inputService) GetError() error {
	return i.err
}

func (i *inputService) GetFilename() string {
	return i.filename
}

/* Contructor input service */
func NewInputService() InputService {
	var i = &inputService{}
	i.parseInput()
	return i
}

func ShowHelp() {
	fmt.Print("bpbib <flag> \"<filename | dafpus string>\"\n",
		"Flags:\n",
		"\t<no-flag>\t: Read directly from command line.\n",
		"\t-f\t: Read multiple from file.\n",
		"\t-h\t: Print out the help.\n",
	)
}
