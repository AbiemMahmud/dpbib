package core

import (
	"log"
	"regexp"
	"strconv"
	"strings"
)

type Author struct {
	FirstName string
	LastName  string
}
type Page struct {
	FirstPage uint16
	LastPage  uint16
}
type BibObject struct {
	Authors []Author
	Year    uint16
	Title   string
	Journal string
	Volume  uint16
	Number  uint16
	Page    Page
}

var (
	FORMAT_ERR = "Incorrect Format"
)

func Process(s string) BibObject {
	var bib BibObject
	var first, second string

	first, second, found := MainCut(s)
	if !found {
		log.Fatal(FORMAT_ERR)
	}

	first = TrimString(first)
	second = TrimString(second)

	authors, year, err := DoFirst(first)
	if err != nil {
		log.Fatal(err)
	}

	title, journal, volume, number, page, err := DoSecond(second)
	if err != nil {
		log.Fatal(err)
	}

	bib = BibObject{
		Authors: authors,
		Year:    year,
		Title:   title,
		Journal: journal,
		Volume:  volume,
		Number:  number,
		Page:    page,
	}

	return bib
}

/* Extract the Authors and Year from the first half of the cut */
func DoFirst(s string) (authors []Author, year uint16, err error) {
	// Rahmadana, J., Khawani, A., & Roza, M. (2023).
	stripAmp := regexp.MustCompile(`&\s*`)

	// Diawali Nama belakang, diikuti <koma> dan/atau whitespace
	// kemudian Inisial dan titik
	authorsPattern := regexp.MustCompile(`[A-Z][A-Za-z]+,\s*([A-Z]\.)*`)

	// Capture 4 digit number
	yearPattern := regexp.MustCompile(`\d{4}`)

	stripped := stripAmp.ReplaceAll([]byte(s), []byte("")) // delete <ampersand> symbols
	authorList := authorsPattern.FindAllString(string(stripped), -1)
	yearString := yearPattern.FindString(s)

	// Result :
	// Rahmadana, J.
	// Khawani, A.
	// Roza, M.

	for _, author := range authorList {
		transformed := TransformAuthor(author)
		authors = append(authors, transformed)
	}

	year64, err := strconv.Atoi(yearString)
	if err != nil {
		return authors, 0, err
	}

	return authors, uint16(year64), nil
}

func DoSecond(s string) (title, journal string, volume, number uint16, page Page, err error) {
	splitted := strings.Split(s, ".")
	title = TrimString(splitted[0])
	journal_info := TrimString(splitted[1])
	// Split Result:
	// title: Penerapan Model Problem Based Learning untuk Meningkatkan Kemampuan Berpikir Kritis siswa Sekolah Dasar.
	// journal_info: Jurnal Basicedu, 7(1), 224–230.

	journal_info = strings.ReplaceAll(journal_info, "–", "-")

	journalPattern := regexp.MustCompile(`(.*\w)\s*,`)
	volumePattern := regexp.MustCompile(`(\d+)\(\d+\)`)
	numberPattern := regexp.MustCompile(`\d+\((\d+)\)`)

	journal = journalPattern.FindStringSubmatch(journal_info)[1]
	volumeString := volumePattern.FindStringSubmatch(journal_info)[1]
	numberString := numberPattern.FindStringSubmatch(journal_info)[1]

	volume64, err := strconv.Atoi(volumeString)
	if err != nil {
		return
	}
	volume = uint16(volume64)

	number64, err := strconv.Atoi(numberString)
	if err != nil {
		return
	}
	number = uint16(number64)

	page, err = ExtractPages(journal_info)
	if err != nil {
		return
	}

	return title, journal, volume, number, page, nil
}

func ExtractPages(journal_info string) (page Page, err error) {
	var fp, lp int
	if strings.Contains(journal_info, "-") {
		pagesPattern := regexp.MustCompile(`(\d+)-(\d+)`)
		pages := pagesPattern.FindStringSubmatch(journal_info)

		fp, err = strconv.Atoi(pages[1])
		if err != nil {
			return
		}
		lp, err = strconv.Atoi(pages[2])
		if err != nil {
			return
		}
		page = Page{
			FirstPage: uint16(fp),
			LastPage:  uint16(lp),
		}
	} else {
		pagesPattern := regexp.MustCompile(`(\d+)\.`)
		pages := pagesPattern.FindStringSubmatch(journal_info)[1]

		fp, err = strconv.Atoi(pages)
		if err != nil {
			return
		}
		page = Page{
			FirstPage: uint16(fp),
			LastPage:  uint16(fp),
		}
	}
	return
}
