package io

import (
	"dafpus-bib/core"
	"dafpus-bib/errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

/* Menyimpan sega sesuatu yang berkaitan dengan output */
type outputService struct {
	filepath string
	path     string
}
type OutputService interface {
	WriteToFile(bib core.BibObject) error
	GetFilePath() string
	GetPath() string
}

/* Contructor */
func NewOutputService() OutputService {
	return &outputService{}
}

func (o *outputService) GetFilePath() string {
	return o.filepath
}
func (o *outputService) GetPath() string {
	return o.path
}

func (o *outputService) WriteToFile(bib core.BibObject) error {
	// Buat folder
	path, err := os.Getwd()
	if err != nil {
		return err
	}
	path += "/bibs"

	// 0644 bit berarti rw-r--r-- (owner, group, user)
	// read write hanya untuk owner
	err = os.MkdirAll(path, 0644)
	if err != nil {
		return errors.NewError(errors.CREATE_DIR_FAILED, err)
	}

	citeKey := fmt.Sprintf("%s%d%s", bib.Authors[0].LastName, bib.Year, strings.Fields(bib.Title)[0])
	filename := citeKey + ".bib"
	filePath := filepath.Join(path, filename)

	// simpan metadata ke struct
	o.filepath = filePath
	o.path = path

	var authors strings.Builder
	pages := ""

	// Menyatukan semua author menjadi satu string
	for i, author := range bib.Authors {
		var a, fullname string
		if author.LastName == "" || author.LastName == " " {
			fullname = author.FirstName
		} else {
			fullname = author.LastName + ", " + author.FirstName
		}

		if i == 0 {
			a = fullname
		} else {
			a = " and " + fullname
		}

		authors.WriteString(a)
	}

	// Jika hanya satu halaman
	if bib.Page.LastPage == bib.Page.FirstPage {
		pages = fmt.Sprintf("%d", bib.Page.FirstPage)
	} else {
		pages = fmt.Sprintf("%d--%d", bib.Page.FirstPage, bib.Page.LastPage)
	}

	template := `@article{%s,
  title={%s},
  author={%s},
  journal={%s},
  volume={%d},
  number={%d},
  pages={%s},
  year={%d}
}`
	data := fmt.Sprintf(template,
		citeKey,
		bib.Title,
		authors.String(),
		bib.Journal,
		bib.Volume,
		bib.Number,
		pages,
		bib.Year,
	)
	err = os.WriteFile(filePath, []byte(data), 0644)
	if err != nil {
		return errors.NewError(errors.WRITE_FILE_FAILED, err)
	}

	return nil
}

// ===== Template ====
// @article{lestari2024pengaruh,
//   title={Pengaruh Penggunaan Media Audiovisual terhadap Pemahaman Kebhinekaan Indonesia di SMP Islam Man’baul Ulum},
//   author={Lestari, Dina and Amanta, Asha Leona and Wahidin, Darto and others},
//   journal={PTK: Jurnal Tindakan Kelas},
//   volume={5},
//   number={1},
//   pages={192--206},
//   year={2024}
// }
