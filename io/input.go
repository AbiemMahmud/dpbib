package io

import (
	"dafpus-bib/core"
	dp_errors "dafpus-bib/errors"
	"fmt"
	"os"
)

type Flags int
type Err error

const (
	READ_COMMAND Flags = iota
	READ_FILE
	SHOW_HELP
)

func GetFlag() (Flags, error) {
	arg_len := len(os.Args)
	// No args case
	if arg_len < 2 {
		return 0, dp_errors.INPUT_ERROR
	}

	flag := os.Args[1]

	switch flag {
	case "-f":
		return READ_FILE, nil
	case "-h":
		return SHOW_HELP, nil
	default:
		// default flag, directly read from command
		return READ_COMMAND, nil
	}
}

func ReadCommand() (err error) {
	raw := os.Args[1]
	fmt.Println("Processing the input...")
	bib, err := core.Process(raw)
	if err != nil {
		return
	}
	fmt.Println("Write to file...")
	err = WriteToFile(bib)
	if err != nil {
		return
	}
	fmt.Println("Write successfully")
	return
}

func ShowHelp() {
	fmt.Print("bpbib <flag> \"<filename | dafpus string>\"\n",
		"Flags:\n",
		"\t<no-flag>\t: Read directly from command line.\n",
		"\t-f\t: Read multiple from file.\n",
		"\t-h\t: Print out the help.\n",
	)
}
