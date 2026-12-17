package main

import "fmt"

const NMAX int = 100

type Tugas struct {
	ID       int
	Judul    string
	Kategori string
	Deadline string
	Status   string
}

var dataTugas [NMAX]Tugas
var jumlahTugas int

func main() {
	var pilihan int

	for {
		fmt.Println("\n===== MANAJEMEN TUGAS HARIAN =====")
		fmt.Println("1. Tambah Tugas")
		fmt.Println("2. Tampilkan Tugas")
		fmt.Println("3. Edit Tugas")
		fmt.Println("4. Hapus Tugas")
		fmt.Println("5. Cari Kategori")
		fmt.Println("6. Cari Deadline")
		fmt.Println("7. Sort Deadline Asc")
		fmt.Println("8. Sort Deadline Desc")
		fmt.Println("9. Sort Status Asc")
		fmt.Println("10. Sort Status Desc")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			tambahTugas()
		case 2:
			tampilkanTugas()
		case 3:
			editTugas()
		case 4:
			hapusTugas()
		case 5:
			cariKategori()
		case 6:
			cariDeadline()
		case 7:
			sortDeadlineAsc()
			fmt.Println("Data berhasil diurutkan ascending.")
		case 8:
			sortDeadlineDesc()
			fmt.Println("Data berhasil diurutkan descending.")
		case 9:
			sortStatusAsc()
			fmt.Println("Data berhasil diurutkan ascending.")
		case 10:
			sortStatusDesc()
			fmt.Println("Data berhasil diurutkan descending.")
		case 0:
			fmt.Println("Program selesai.")
			return
		default:
			fmt.Println("Menu tidak tersedia.")
		}
	}
}

func tambahTugas() {
	if jumlahTugas >= NMAX {
		fmt.Println("Data penuh.")
	} else {
		var tugas Tugas

		fmt.Print("ID: ")
		fmt.Scan(&tugas.ID)

		fmt.Print("Judul: ")
		fmt.Scan(&tugas.Judul)

		fmt.Print("Kategori: ")
		fmt.Scan(&tugas.Kategori)

		fmt.Print("Deadline: ")
		fmt.Scan(&tugas.Deadline)

		fmt.Print("Status (Selesai/Belum): ")
		fmt.Scan(&tugas.Status)

		dataTugas[jumlahTugas] = tugas
		jumlahTugas++

		fmt.Println("Tugas berhasil ditambahkan.")
	}
}

func tampilkanTugas() {
	var i int

	if jumlahTugas == 0 {
		fmt.Println("Belum ada data.")
	} else {
		for i = 0; i < jumlahTugas; i++ {
			fmt.Println("---------------")
			fmt.Println("ID       :", dataTugas[i].ID)
			fmt.Println("Judul    :", dataTugas[i].Judul)
			fmt.Println("Kategori :", dataTugas[i].Kategori)
			fmt.Println("Deadline :", dataTugas[i].Deadline)
			fmt.Println("Status   :", dataTugas[i].Status)
		}
	}
}

func editTugas() {
	var id, i int
	var ketemu bool

	fmt.Print("Masukkan ID tugas: ")
	fmt.Scan(&id)

	ketemu = false
	i = 0

	for i < jumlahTugas && !ketemu {
		if dataTugas[i].ID == id {
			ketemu = true

			fmt.Print("Judul baru: ")
			fmt.Scan(&dataTugas[i].Judul)

			fmt.Print("Kategori baru: ")
			fmt.Scan(&dataTugas[i].Kategori)

			fmt.Print("Deadline baru: ")
			fmt.Scan(&dataTugas[i].Deadline)

			fmt.Print("Status baru: ")
			fmt.Scan(&dataTugas[i].Status)

			fmt.Println("Data berhasil diubah.")
		}
		i++
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan.")
	}
}

func hapusTugas() {
	var id, i, j int
	var ketemu bool

	fmt.Print("Masukkan ID tugas: ")
	fmt.Scan(&id)

	ketemu = false
	i = 0

	for i < jumlahTugas && !ketemu {
		if dataTugas[i].ID == id {
			ketemu = true

			for j = i; j < jumlahTugas-1; j++ {
				dataTugas[j] = dataTugas[j+1]
			}

			jumlahTugas--
			fmt.Println("Data berhasil dihapus.")
		}
		i++
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan.")
	}
}

func cariKategori() {
	var kategori string
	var i int
	var ketemu bool

	fmt.Print("Masukkan kategori: ")
	fmt.Scan(&kategori)

	ketemu = false

	for i = 0; i < jumlahTugas; i++ {
		if dataTugas[i].Kategori == kategori {
			ketemu = true

			fmt.Println("---------------")
			fmt.Println("ID       :", dataTugas[i].ID)
			fmt.Println("Judul    :", dataTugas[i].Judul)
			fmt.Println("Kategori :", dataTugas[i].Kategori)
			fmt.Println("Deadline :", dataTugas[i].Deadline)
			fmt.Println("Status   :", dataTugas[i].Status)
		}
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan.")
	}
}

func cariDeadline() {
	var deadline string
	var i int
	var ketemu bool

	fmt.Print("Masukkan deadline: ")
	fmt.Scan(&deadline)

	ketemu = false

	for i = 0; i < jumlahTugas; i++ {
		if dataTugas[i].Deadline == deadline {
			ketemu = true

			fmt.Println("---------------")
			fmt.Println("ID       :", dataTugas[i].ID)
			fmt.Println("Judul    :", dataTugas[i].Judul)
			fmt.Println("Kategori :", dataTugas[i].Kategori)
			fmt.Println("Deadline :", dataTugas[i].Deadline)
			fmt.Println("Status   :", dataTugas[i].Status)
		}
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan.")
	}
}

func sortDeadlineAsc() {
	var i, j, idx int
	var temp Tugas

	for i = 0; i < jumlahTugas-1; i++ {
		idx = i

		for j = i + 1; j < jumlahTugas; j++ {
			if dataTugas[j].Deadline < dataTugas[idx].Deadline {
				idx = j
			}
		}

		temp = dataTugas[i]
		dataTugas[i] = dataTugas[idx]
		dataTugas[idx] = temp
	}
}

func sortDeadlineDesc() {
	var i, j, idx int
	var temp Tugas

	for i = 0; i < jumlahTugas-1; i++ {
		idx = i

		for j = i + 1; j < jumlahTugas; j++ {
			if dataTugas[j].Deadline > dataTugas[idx].Deadline {
				idx = j
			}
		}

		temp = dataTugas[i]
		dataTugas[i] = dataTugas[idx]
		dataTugas[idx] = temp
	}
}

func sortStatusAsc() {
	var i, j int
	var temp Tugas

	for i = 1; i < jumlahTugas; i++ {
		temp = dataTugas[i]
		j = i - 1

		for j >= 0 && dataTugas[j].Status > temp.Status {
			dataTugas[j+1] = dataTugas[j]
			j--
		}

		dataTugas[j+1] = temp
	}
}

func sortStatusDesc() {
	var i, j int
	var temp Tugas

	for i = 1; i < jumlahTugas; i++ {
		temp = dataTugas[i]
		j = i - 1

		for j >= 0 && dataTugas[j].Status < temp.Status {
			dataTugas[j+1] = dataTugas[j]
			j--
		}

		dataTugas[j+1] = temp
	}
}
