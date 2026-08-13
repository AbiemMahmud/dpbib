package core

import (
	"dafpus-bib/errors"
	"regexp"
	"strconv"
	"strings"
)

/* Object struct */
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

/* Parser object */
type parser struct {
	bibParser BibParser
}
type BibParser interface {
	ParseBib(s string) (bib BibObject, err error)
}

func NewParser() BibParser {
	return &parser{}
}

func (p *parser) ParseBib(s string) (bib BibObject, err error) {
	var first, second string

	first, second, found := mainCut(s)
	if !found {
		err = errors.FORMAT_ERR
		return
	}

	first = trimString(first)
	second = trimString(second)

	authors, year, err := parseFirstHalf(first)
	if err != nil {
		return
	}

	title, journal, volume, number, page, err := parseSecondHalf(second)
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

/* Parsing Authors dan Year dari cut pertama */
func parseFirstHalf(s string) (authors []Author, year uint16, err error) {
	// s: Rahmadana, J., Khawani, A., & Roza, M. (2023).

	// Stripping (&) from string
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
		transformed := transformAuthor(author)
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

/* Parsing dari cut yang kedua*/
func parseSecondHalf(s string) (title, journal string, volume, number uint16, page Page, err error) {
	splitted := strings.Split(s, ".")
	// Split Result:
	// title: Penerapan Model Problem Based Learning untuk Meningkatkan Kemampuan Berpikir Kritis siswa Sekolah Dasar.
	// journal_info: Jurnal Basicedu, 7(1), 224–230.

	title = trimString(splitted[0])
	journal_info := trimString(splitted[1])

	journal_info = strings.ReplaceAll(journal_info, "–", "-") // Mengganti dengan simbol yang umum

	journalPattern := regexp.MustCompile(`\s*([^,]*)`)
	volNumPattern := regexp.MustCompile(`(\d+)\((\d+)\)`) // memiliki 2 capture group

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

	page, err = parsePages(journal_info)
	if err != nil {
		return
	}

	return title, journal, volume, number, page, nil
}

/* Transformasi halaman dari bentuk string menjadi struct page*/
func parsePages(journal_info string) (page Page, err error) {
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
	} else { // Untuk kasus satu halaman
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
