package main

import "fmt"

const NMAX = 100

type Lagu struct {
	judul  string
	artis  string
	genre  string
	rating int
}

// Global variable only for the main storage as permitted
var data [NMAX]Lagu
var n int

// ================= MENU =================
func menu() {
	fmt.Println("\n=== Koleksi Musik ===")
	fmt.Println("1. Tambah lagu")
	fmt.Println("2. Tampilkan lagu")
	fmt.Println("3. Ubah lagu")
	fmt.Println("4. Hapus lagu")
	fmt.Println("5. Cari artis (Sequential)")
	fmt.Println("6. Filter genre (Sequential)")
	fmt.Println("7. Urut rating (Insertion)")
	fmt.Println("8. Cari rating (Binary)")
	fmt.Println("9. Urut rating (Selection)")
	fmt.Println("0. Keluar")
	fmt.Print("Pilih: ")
}

// ================= TAMBAH =================
// Menambahkan data lagu ke dalam array
func tambah(tab *[NMAX]Lagu, n *int) {
	if *n >= NMAX {
		fmt.Println("Data penuh")
		return
	}

	fmt.Print("Judul  : ")
	fmt.Scan(&tab[*n].judul)
	fmt.Print("Artis  : ")
	fmt.Scan(&tab[*n].artis)
	fmt.Print("Genre  : ")
	fmt.Scan(&tab[*n].genre)
	fmt.Print("Rating : ")
	fmt.Scan(&tab[*n].rating)

	*n = *n + 1
	fmt.Println("Lagu ditambahkan")
}

// ================= TAMPIL =================
// Menampilkan seluruh data lagu
func tampil(tab [NMAX]Lagu, n int) {
	var i int

	if n == 0 {
		fmt.Println("Data kosong")
		return
	}

	for i = 0; i < n; i++ {
		fmt.Println(i+1, tab[i].judul, "-", tab[i].artis,
			"|", tab[i].genre, "|", tab[i].rating)
	}
}

// ================= UBAH =================
// Mengubah data lagu berdasarkan indeks yang dipilih
func ubah(tab *[NMAX]Lagu, n int) {
	var no int

	if n == 0 {
		fmt.Println("Data kosong")
		return
	}

	tampil(*tab, n)
	fmt.Print("Nomor lagu: ")
	fmt.Scan(&no)
	no = no - 1

	if no < 0 || no >= n {
		fmt.Println("Nomor tidak valid")
		return
	}

	fmt.Print("Judul baru  : ")
	fmt.Scan(&tab[no].judul)
	fmt.Print("Artis baru  : ")
	fmt.Scan(&tab[no].artis)
	fmt.Print("Genre baru  : ")
	fmt.Scan(&tab[no].genre)
	fmt.Print("Rating baru : ")
	fmt.Scan(&tab[no].rating)

	fmt.Println("Data diubah")
}

// ================= HAPUS =================
// Menghapus data lagu tertentu
func hapus(tab *[NMAX]Lagu, n *int) {
	var no int
	var i int

	if *n == 0 {
		fmt.Println("Data kosong")
		return
	}

	tampil(*tab, *n)
	fmt.Print("Nomor lagu: ")
	fmt.Scan(&no)
	no = no - 1

	if no < 0 || no >= *n {
		fmt.Println("Nomor tidak valid")
		return
	}

	for i = no; i < *n-1; i++ {
		tab[i] = tab[i+1]
	}
	*n = *n - 1

	fmt.Println("Data dihapus")
}

// ================= SEQUENTIAL SEARCH =================
// Mencari lagu berdasarkan nama artis
func cariArtis(tab [NMAX]Lagu, n int) {
	var nama string
	var i int
	var ketemu bool

	fmt.Print("Artis: ")
	fmt.Scan(&nama)

	for i = 0; i < n; i++ {
		if tab[i].artis == nama {
			fmt.Println(tab[i].judul, "| Rating:", tab[i].rating)
			ketemu = true
		}
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan")
	}
}

// Filter data berdasarkan genre
func filterGenre(tab [NMAX]Lagu, n int) {
	var g string
	var i int
	var ada bool

	fmt.Print("Genre: ")
	fmt.Scan(&g)

	for i = 0; i < n; i++ {
		if tab[i].genre == g {
			fmt.Println(tab[i].judul, "-", tab[i].artis)
			ada = true
		}
	}

	if !ada {
		fmt.Println("Data tidak ditemukan")
	}
}

// ================= INSERTION SORT =================
// Mengurutkan data menggunakan Insertion Sort
// param naik: true untuk ascending, false untuk descending
func insertionSort(tab *[NMAX]Lagu, n int, naik bool) {
	var i, j int
	var temp Lagu

	for i = 1; i < n; i++ {
		temp = tab[i]
		j = i - 1

		if naik {
			// Ascending (Naik): geser jika data sebelumnya > temp
			for j >= 0 && tab[j].rating > temp.rating {
				tab[j+1] = tab[j]
				j = j - 1
			}
		} else {
			// Descending (Turun): geser jika data sebelumnya < temp
			for j >= 0 && tab[j].rating < temp.rating {
				tab[j+1] = tab[j]
				j = j - 1
			}
		}
		tab[j+1] = temp
	}

	if naik {
		fmt.Println("Data diurutkan (Insertion - Ascending)")
	} else {
		fmt.Println("Data diurutkan (Insertion - Descending)")
	}
}

// ================= SELECTION SORT =================
// Mengurutkan data menggunakan Selection Sort
// param naik: true untuk ascending, false untuk descending
func selectionSort(tab *[NMAX]Lagu, n int, naik bool) {
	var i, j, idx int
	var temp Lagu

	for i = 0; i < n-1; i++ {
		idx = i
		for j = i + 1; j < n; j++ {
			if naik {
				// Ascending: cari yang lebih kecil
				if tab[j].rating < tab[idx].rating {
					idx = j
				}
			} else {
				// Descending: cari yang lebih besar
				if tab[j].rating > tab[idx].rating {
					idx = j
				}
			}
		}
		temp = tab[i]
		tab[i] = tab[idx]
		tab[idx] = temp
	}

	if naik {
		fmt.Println("Data diurutkan (Selection - Ascending)")
	} else {
		fmt.Println("Data diurutkan (Selection - Descending)")
	}
}

// ================= BINARY SEARCH =================
// Mencari data rating tertentu dengan Binary Search
// Prasyarat: Data harus terurut (secara default kita asumsikan user sudah mengurutkan,
// atau kita urutkan dulu secara ascending agar binary search valid)
func binarySearch(tab [NMAX]Lagu, n int) {
	var cari int
	var kiri, kanan, mid int
	var found bool

	// Binary search membutuhkan data terurut.
	// Jika data belum terurut, hasilnya bisa salah.
	// Di sini kita asumsikan user melakukan pencarian setelah sorting ascending.
	// Jika ingin otomatis, kita bisa panggil sorting dulu.
	// Namun untuk tujuan belajar, kita biarkan apa adanya dan beri info.

	fmt.Print("Cari rating: ")
	fmt.Scan(&cari)

	kiri = 0
	kanan = n - 1

	for kiri <= kanan && !found {
		mid = (kiri + kanan) / 2

		if tab[mid].rating == cari {
			fmt.Println("Ketemu:", tab[mid].judul, "-", tab[mid].artis)
			found = true
		} else if tab[mid].rating < cari {
			kiri = mid + 1
		} else {
			kanan = mid - 1
		}
	}

	if !found {
		fmt.Println("Data tidak ditemukan")
	}
}

// Helper untuk meminta input urutan sort
func mintaUrutan() bool {
	var pil int
	fmt.Print("1. Ascending (Naik)\n2. Descending (Turun)\nPilih: ")
	fmt.Scan(&pil)
	return pil == 1
}

// ================= MAIN =================
func main() {
	var pilih int
	var naik bool

	for {
		menu()
		fmt.Scan(&pilih)

		if pilih == 0 {
			break
		}

		// Clean from loops using continue/break? No, structure with if-else if is allowed.
		if pilih == 1 {
			tambah(&data, &n)
		} else if pilih == 2 {
			tampil(data, n)
		} else if pilih == 3 {
			ubah(&data, n)
		} else if pilih == 4 {
			hapus(&data, &n)
		} else if pilih == 5 {
			cariArtis(data, n)
		} else if pilih == 6 {
			filterGenre(data, n)
		} else if pilih == 7 {
			naik = mintaUrutan()
			insertionSort(&data, n, naik)
			tampil(data, n)
		} else if pilih == 8 {
			// Binary Search biasanya butuh data terurut Ascending
			// Kita bisa peringatkan atau otomatis sort.
			// Mari kita asumsikan user paham, atau kita sort dulu.
			// Supaya aman dan sesuai "kebenaran algoritma", kita sort Ascending dulu.
			fmt.Println("(Mengurutkan data secara Ascending untuk keperluan Binary Search...)")
			selectionSort(&data, n, true)
			binarySearch(data, n)
		} else if pilih == 9 {
			naik = mintaUrutan()
			selectionSort(&data, n, naik)
			tampil(data, n)
		}
	}
}
