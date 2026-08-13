package utils

import (
	"dafpus-bib/core"
	"fmt"
	"os"
)

func PrintSlice(v ...any) {
	for i, val := range v {
		fmt.Printf("%v: %v\n", i, val)
	}
}

/* Mencetak pesan error, kemudian terminasi program*/
func PrintFatal(e error) {
	fmt.Println("----- ERROR -----")
	fmt.Println(e.Error())
	fmt.Println("-----------------")
	os.Exit(1)
}

func PrintResult(bib core.BibObject) {
	fmt.Printf("Authors: %v\nJournal: %v\nNumber: %v\nFirstPage: %v\nLastPage: %v\nTitle: %v\nVolume: %v\nYear: %v\n",
		bib.Authors,
		bib.Journal,
		bib.Number,
		bib.Page.FirstPage,
		bib.Page.LastPage,
		bib.Title,
		bib.Volume,
		bib.Year,
	)
}
