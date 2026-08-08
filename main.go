package main

import (
	dp_io "dafpus-bib/io"
	"fmt"
)

func main() {
	// s2 := "Penerapan Model Problem Based Learning untuk Meningkatkan Kemampuan Berpikir Kritis siswa Sekolah Dasar. Jurnal Basicedu, 7(1), 223-230. https://doi.org/10.31004/basicedu.v7i1.4278"
	// s1 := "Pengaruh Penggunaan Media Audiovisual terhadap Pemahaman Kebhinekaan Indonesia di SMP Islam Man’baul Ulum. PTK: Jurnal Tindakan Kelas , 5(1), 192-206."

	// r1 := regexp.MustCompile(`\.\s*(.*\w)\s*,`)
	// res := r1.FindStringSubmatch(s2)[1]
	// fmt.Println(res)
	// return
	// Get flag
	flag, err := dp_io.GetFlag()
	if err != nil {
		fmt.Print(err)
		return
	}

	switch flag {
	case dp_io.READ_COMMAND:
		dp_io.ReadCommand()
	case dp_io.READ_FILE:
		fmt.Print("Read from file")
	case dp_io.SHOW_HELP:
		dp_io.ShowHelp()
	}

	/* Test cases */
	// raw := "Rahmadana, J., Khawani, A., & Roza, M. (2023). Penerapan Model Problem Based Learning untuk Meningkatkan Kemampuan Berpikir Kritis siswa Sekolah Dasar. Jurnal Basicedu, 7(1), 224–230. https://doi.org/10.31004/basicedu.v7i1.4278"
	// second := "Damayanti, R., Yudiana, K., & Antara, P. A. (2022). Model pembelajaran kooperatif tipe paired storytelling dan pengaruhnya terhadap hasil belajar bahasa Indonesia siswa kelas V sekolah dasar. Indonesian Journal of Instruction, 3(2), 81–91."
	// third := "Azidjah, F. N., Fauziah, S., Sonia, S., Naysitha, W., & Supriyono. (2025). Peran Pancasila dalam Menjaga Kebhinekaan dan Persatuan Bangsa. Jurnal Pendidikan Tambusai, 9(3), 35894–35897"
	// fourth := "Hmelo-Silver, C. E. (2004). Problem-Based Learning: What and How Do Students Learn? Educational Psychology Review, 16(3), 235–266"

	// selected := third

	// bib := core.Process(selected)

	// fmt.Println(selected)
	// PrintResult(bib)
}

/* App Workflow
1. Flags:
	-f : read from file
	-o : output file
	-h : help
*/
