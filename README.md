# DP-BIB

Aplikasi untuk mengubah teks dari daftar pustaka menjadi sebuah file bibTEX, yang dapat diekspor ke dalam aplikasi reference manager seperti Mendeley, dsb.

Dengan adanya program ini, diharapkan dapat memudahkan penulis dalam mengumpulkan dan mengimpor referensi ke dalam reference manager tanpa perlu download atau search secara manual ([baca peringatan](#perhatian)).

# Cara menggunakan

1. Instal go compiler dari https://go.dev/dl/
1. Clone (jika sudah instal git) atau download project dari repo ini (unzip)

```bash
git clone https://github.com/AbiemMahmud/dpbib.git
cd ./dpbib
```

3. Jalankan aplikasi

```bash
go run . <flag> "<filename|string>"
// menampilkan daftar perintah
go run . -h

// tanpa flag, menerima argumen selanjutnya sebagai input
go run . "Audi, K., ..."
```

4. Untuk fungsi membaca file, program akan membaca setiap baris sebagai satu input, pastikan tulis setiap input ke dalam satu baris
5. Program akan otomatis membuat \*.bib file di dalam folder ./bibs yang bisa diekspor ke reference manager

# Perhatian

- Program hanya mengekstrak teks dari string yang diinput
- Program **TIDAK MEMVALIDASI** artikel/reference yang diinput
- Program hanya menerima referensi dalam bentuk artikel/jurnal (fitur selanjutnya)
- Program hanya menerima format standar APA, contohnya:
  Adiyanto, A., & Febrianto, R. (2020). Authentication Of Transaction Process In E-marketplace Based On Blockchaintechnology. Aptisi Transactions On Technopreneurship (ATT), 2(1), 68-74.
- Beberapa edge case belum sepenuhnya tercover
- !! Please report the bug if you encounter one !!
