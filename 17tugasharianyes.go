package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const MAX = 100

type Tugas struct {
	Judul    string
	Kategori string
	Deadline string
	Status   string
}

var dataTugas [MAX]Tugas
var jumlahData int

func bacaInput(prompt string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func tambahTugas() {
	if jumlahData >= MAX {
		fmt.Println("Datanya sudah penuh!")
		return
	}

	var t Tugas

	t.Judul = bacaInput("Judul: ")
	t.Kategori = bacaInput("Kategori: ")
	t.Deadline = bacaInput("Deadline: ")
	t.Status = bacaInput("Status (selesai/belum): ")

	dataTugas[jumlahData] = t
	jumlahData++

	fmt.Println("Tugas berhasil ditambahkan.")
}

func tampilkanTugas() {
	if jumlahData == 0 {
		fmt.Println("Belum ada tugas.")
		return
	}

	fmt.Println("\n===== DAFTAR TUGAS =====")
	for i := 0; i < jumlahData; i++ {
		fmt.Printf("%d. Judul    : %s\n", i+1, dataTugas[i].Judul)
		fmt.Printf("   Kategori : %s\n", dataTugas[i].Kategori)
		fmt.Printf("   Deadline : %s\n", dataTugas[i].Deadline)
		fmt.Printf("   Status   : %s\n", dataTugas[i].Status)
	}
}

func ubahTugas() {
	if jumlahData == 0 {
		fmt.Println("Belum ada tugas.")
		return
	}

	tampilkanTugas()

	input := bacaInput("Masukkan nomor tugas yang ingin diubah: ")
	idx, err := strconv.Atoi(input)

	if err != nil || idx < 1 || idx > jumlahData {
		fmt.Println("Nomor tidak valid.")
		return
	}

	i := idx - 1

	judul := bacaInput("Judul baru: ")
	if judul != "" {
		dataTugas[i].Judul = judul
	}

	kategori := bacaInput("Kategori baru: ")
	if kategori != "" {
		dataTugas[i].Kategori = kategori
	}

	deadline := bacaInput("Deadline baru: ")
	if deadline != "" {
		dataTugas[i].Deadline = deadline
	}

	status := bacaInput("Status baru: ")
	if status != "" {
		dataTugas[i].Status = status
	}

	fmt.Println("Tugas berhasil diubah.")
}

func hapusTugas() {
	if jumlahData == 0 {
		fmt.Println("Belum ada tugas.")
		return
	}

	tampilkanTugas()

	input := bacaInput("Masukkan nomor tugas yang ingin dihapus: ")
	idx, err := strconv.Atoi(input)

	if err != nil || idx < 1 || idx > jumlahData {
		fmt.Println("Nomor tidak valid.")
		return
	}

	idx--

	for i := idx; i < jumlahData-1; i++ {
		dataTugas[i] = dataTugas[i+1]
	}

	jumlahData--

	fmt.Println("Tugas berhasil dihapus.")
}

func sequentialSearchKategori(kategori string) {
	found := false

	for i := 0; i < jumlahData; i++ {
		if strings.EqualFold(dataTugas[i].Kategori, kategori) {

			fmt.Printf("\nJudul    : %s\n", dataTugas[i].Judul)
			fmt.Printf("Kategori : %s\n", dataTugas[i].Kategori)
			fmt.Printf("Deadline : %s\n", dataTugas[i].Deadline)
			fmt.Printf("Status   : %s\n", dataTugas[i].Status)

			found = true
		}
	}

	if !found {
		fmt.Println("Kategori tidak ditemukan.")
	}
}

func cariKategoriMenu() {
	if jumlahData == 0 {
		fmt.Println("Belum ada tugas.")
		return
	}

	kategori := bacaInput("Masukkan kategori yang dicari: ")
	sequentialSearchKategori(kategori)
}

func binarySearchDeadline(deadline string) int {
	low := 0
	high := jumlahData - 1

	for low <= high {
		mid := (low + high) / 2

		if dataTugas[mid].Deadline == deadline {
			return mid
		} else if dataTugas[mid].Deadline < deadline {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return -1
}

func cariDeadlineMenu() {
	if jumlahData == 0 {
		fmt.Println("Belum ada tugas.")
		return
	}

	deadline := bacaInput("Masukkan deadline yang dicari: ")

	selectionSortDeadline(true)

	idx := binarySearchDeadline(deadline)

	if idx == -1 {
		fmt.Println("Deadline tidak ditemukan.")
		return
	}

	fmt.Println("\nData ditemukan:")
	fmt.Printf("Judul    : %s\n", dataTugas[idx].Judul)
	fmt.Printf("Kategori : %s\n", dataTugas[idx].Kategori)
	fmt.Printf("Deadline : %s\n", dataTugas[idx].Deadline)
	fmt.Printf("Status   : %s\n", dataTugas[idx].Status)
}

func selectionSortDeadline(asc bool) {
	for i := 0; i < jumlahData-1; i++ {
		idx := i

		for j := i + 1; j < jumlahData; j++ {

			if asc {
				if dataTugas[j].Deadline < dataTugas[idx].Deadline {
					idx = j
				}
			} else {
				if dataTugas[j].Deadline > dataTugas[idx].Deadline {
					idx = j
				}
			}
		}

		dataTugas[i], dataTugas[idx] =
			dataTugas[idx], dataTugas[i]
	}
}

func insertionSortStatus(asc bool) {
	for i := 1; i < jumlahData; i++ {

		temp := dataTugas[i]
		j := i - 1

		if asc {

			for j >= 0 &&
				statusValue(dataTugas[j].Status) >
					statusValue(temp.Status) {

				dataTugas[j+1] = dataTugas[j]
				j--
			}

		} else {

			for j >= 0 &&
				statusValue(dataTugas[j].Status) <
					statusValue(temp.Status) {

				dataTugas[j+1] = dataTugas[j]
				j--
			}
		}

		dataTugas[j+1] = temp
	}
}

func statusValue(status string) int {
	if strings.EqualFold(status, "belum") {
		return 0
	}

	if strings.EqualFold(status, "selesai") {
		return 1
	}

	return 2
}

func urutkanTugasMenu() {
	if jumlahData == 0 {
		fmt.Println("Belum ada tugas.")
		return
	}

	fmt.Println("\n=== MENU SORTING ===")
	fmt.Println("1. Deadline Ascending")
	fmt.Println("2. Deadline Descending")
	fmt.Println("3. Status Belum")
	fmt.Println("4. Status Selesai")

	pilih := bacaInput("Pilih: ")

	switch pilih {

	case "1":
		selectionSortDeadline(true)

	case "2":
		selectionSortDeadline(false)

	case "3":
		insertionSortStatus(true)

	case "4":
		insertionSortStatus(false)

	default:
		fmt.Println("Pilihan tidak valid.")
		return
	}

	fmt.Println("Data berhasil diurutkan.")
	tampilkanTugas()
}

func menu() {
	for {

		fmt.Println("\n===== MENU TUGAS HARIAN =====")
		fmt.Println("1. Tambah Tugas")
		fmt.Println("2. Lihat Tugas")
		fmt.Println("3. Ubah Tugas")
		fmt.Println("4. Hapus Tugas")
		fmt.Println("5. Cari Berdasarkan Kategori")
		fmt.Println("6. Cari Berdasarkan Deadline")
		fmt.Println("7. Urutkan Tugas")
		fmt.Println("8. Keluar")

		pilih := bacaInput("Pilih menu: ")

		switch pilih {

		case "1":
			tambahTugas()

		case "2":
			tampilkanTugas()

		case "3":
			ubahTugas()

		case "4":
			hapusTugas()

		case "5":
			cariKategoriMenu()

		case "6":
			cariDeadlineMenu()

		case "7":
			urutkanTugasMenu()

		case "8":
			fmt.Println("Terima kasih.")
			return

		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func main() {
	menu()
}
