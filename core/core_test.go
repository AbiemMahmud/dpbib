package core

import (
	"testing"
)

func TestParser(t *testing.T) {
	parser := NewParser()
	raw := "Anjani, P., Aryaningrum, K., & Suryani, I. (2022). Pengaruh Ice Breaking terhadap Motivasi Belajar Siswa pada Pembelajaran IPS Kelas V SD Negeri 91 Palembang. JS (Jurnal Sekolah), 7(1), 128–135."
	got, err := parser.ParseBib(raw)
	expect := BibObject{
		Year:    2022,
		Title:   "Pengaruh Ice Breaking terhadap Motivasi Belajar Siswa pada Pembelajaran IPS Kelas V SD Negeri 91 Palembang",
		Journal: "JS (Jurnal Sekolah)",
		Volume:  7,
		Number:  1,
		Page:    Page{FirstPage: 128, LastPage: 135},
	}
	if err != nil || got.Title != expect.Title || got.Year != expect.Year {
		t.Errorf("Failed")
	}
}
func TestParsePages(t *testing.T) {
	got, err := parsePages("JS (Jurnal Sekolah), 7(1), 128–135")
	expect := Page{
		FirstPage: 128, LastPage: 135,
	}

	if err != nil || got.LastPage != expect.LastPage {
		t.Errorf("ParsePages gagal")
	}
}

func TestParsePagesInvalid(t *testing.T) {
	got, err := parsePages("JS (Jurnal Sekolah), 7(1), er–135")
	expect := Page{
		FirstPage: 128, LastPage: 135,
	}

	if err != nil || got.LastPage != expect.LastPage {
		t.Error("ParsePages gagal")
	}
}
