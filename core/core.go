package core

import (
	"dafpus-bib/errors"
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

func Process(s string) (bib BibObject, err error) {
	var first, second string

	first, second, found := MainCut(s)
	if !found {
		err = errors.FORMAT_ERR
		return
	}

	first = TrimString(first)
	second = TrimString(second)

	authors, year, err := DoFirst(first)
	if err != nil {
		return
	}

	title, journal, volume, number, page, err := DoSecond(second)
	if err != nil {
		return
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

	return
}

/* Extract the Authors and Year from the first half of the cut */
func DoFirst(s string) (authors []Author, year uint16, err error) {
	// Rahmadana, J., Khawani, A., & Roza, M. (2023).
	stripAmp := regexp.MustCompile(`&\s*`)

	// Diawali Nama belakang, diikuti <koma> dan/atau whitespace
	// kemudian Inisial dan titik
	authorsPattern := regexp.MustCompile(`[A-Z][^,]+,\s?([A-Z]\.\s?)*`)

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
		err = errors.NewError(errors.CONVERSION_ERROR, err)
		return
	}

	year = uint16(year64)
	return
}

func DoSecond(s string) (title, journal string, volume, number uint16, page Page, err error) {
	splitted := strings.Split(s, ".")
	// Split Result:
	// title: Penerapan Model Problem Based Learning untuk Meningkatkan Kemampuan Berpikir Kritis siswa Sekolah Dasar.
	// journal_info: Jurnal Basicedu, 7(1), 224–230.

	title = TrimString(splitted[0])
	journal_info := TrimString(splitted[1])

	journal_info = strings.ReplaceAll(journal_info, "–", "-") // replace in case of using different hyphen

	journalPattern := regexp.MustCompile(`\s*([^,]*)`)
	volNumPattern := regexp.MustCompile(`(\d+)\((\d+)\)`)

	// FindStringSubmatch => capture group (pattern inside parenthesis) is included as element
	journal_match := journalPattern.FindStringSubmatch(journal_info)
	if len(journal_match) < 2 {
		err = errors.FORMAT_ERR
		return
	}

	vol_and_num_match := volNumPattern.FindStringSubmatch(journal_info)
	if len(vol_and_num_match) < 3 {
		err = errors.FORMAT_ERR
		return
	}
	journal = journal_match[1]
	volumeString := vol_and_num_match[1]
	numberString := vol_and_num_match[2]

	volume64, err := strconv.Atoi(volumeString)
	if err != nil {
		err = errors.NewError(errors.CONVERSION_ERROR, err)
		return
	}
	volume = uint16(volume64)

	number64, err := strconv.Atoi(numberString)
	if err != nil {
		err = errors.NewError(errors.CONVERSION_ERROR, err)
		return
	}
	number = uint16(number64)

	page, err = ExtractPages(journal_info)
	if err != nil {
		return
	}

	return title, journal, volume, number, page, nil
}

/* Transform pages string, into page object */
func ExtractPages(journal_info string) (page Page, err error) {
	var fp, lp int
	if strings.Contains(journal_info, "-") {
		pagesPattern := regexp.MustCompile(`(\d+)-(\d+)`)
		pages := pagesPattern.FindStringSubmatch(journal_info)
		if len(pages) < 3 {
			err = errors.FORMAT_ERR
			return
		}

		fp, err = strconv.Atoi(pages[1])
		if err != nil {
			errors.NewError(errors.CONVERSION_ERROR, err)
			return
		}
		lp, err = strconv.Atoi(pages[2])
		if err != nil {
			errors.NewError(errors.CONVERSION_ERROR, err)
			return
		}
		page = Page{
			FirstPage: uint16(fp),
			LastPage:  uint16(lp),
		}
	} else { // in case of only one page long
		pagesPattern := regexp.MustCompile(`(\d+)\.*$`)
		pages := pagesPattern.FindStringSubmatch(journal_info)
		if len(pages) < 2 {
			err = errors.FORMAT_ERR
			return
		}

		fp, err = strconv.Atoi(pages[1])
		if err != nil {
			errors.NewError(errors.CONVERSION_ERROR, err)
			return
		}
		page = Page{
			FirstPage: uint16(fp),
			LastPage:  uint16(fp),
		}
	}
	return
}
