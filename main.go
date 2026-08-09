package main

import (
	dp_io "dafpus-bib/io"
	"dafpus-bib/utils"
	"fmt"
)

func main() {
	// Get flag
	flag, err := dp_io.GetFlag()
	if err != nil {
		utils.PrintError(err)
		return
	}

	switch flag {
	case dp_io.READ_COMMAND:
		err = dp_io.ReadCommand()
		if err != nil {
			utils.PrintError(err)
		}
	case dp_io.READ_FILE:
		fmt.Print("Read from file")
	case dp_io.SHOW_HELP:
		dp_io.ShowHelp()
	}
}

/* App Workflow
1. Flags:
	-f : read from file
	-o : output file
	-h : help
*/
