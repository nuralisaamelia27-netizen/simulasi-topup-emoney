package main

import "fmt"

func main() {
	var nomorKartu, pilihanBayar, ulang string
	var pilihanNominal int
	var saldoAwal, nominalTopup, biayaAdmin, totalBayar, uangTunai, saldoAkhir float64
	var isPromo, valid bool

	// Langkah 1: input nomor kartu & saldo awal
	fmt.Println("==========================================")
	fmt.Println("    APLIKASI TOP-UP E-MONEY MANDIRI       ")
	fmt.Println("==========================================")

	// Validasi nomor kartu (wajib 16 digit angka)
	valid = false
	for !valid {
		fmt.Print("Masukan nomor kartu e-money mandiri (16 digit) : ")
		fmt.Scanln(&nomorKartu)

		if len(nomorKartu) == 16 {
			semuaAngka := true
			for i := 0; i < len(nomorKartu); i++ {
				if nomorKartu[i] < '0' || nomorKartu[i] > '9' {
					semuaAngka = false
				}
			}

			if semuaAngka {
				valid = true
			} else {
				fmt.Println("Nomor kartu tidak valid! Harus berupa angka semua.")
			}
		} else {
			fmt.Println("Nomor kartu tidak valid! Jumlah digit harus 16 angka.")
		}
	}

	// Validasi saldo awal (tidak boleh minus)
	valid = false
	for !valid {
		fmt.Print("Masukan saldo awal e-money mandiri : Rp")
		fmt.Scanln(&saldoAwal)

		if saldoAwal >= 0 {
			valid = true
		} else {
			fmt.Println("Saldo awal tidak valid! Saldo tidak boleh minus.")
		}
	}

	fmt.Println("-- DETAIL SALDO ANDA --")
	fmt.Println("Nomor Kartu : ", nomorKartu)
	fmt.Printf("Saldo Awal  : Rp. %.0f\n", saldoAwal)

	// Validasi konfirmasi lanjut (hanya menerima y/Y atau n/N)
	valid = false
	for !valid {
		fmt.Print("Lanjut Top-Up? (y/n) : ")
		fmt.Scanln(&ulang)

		if ulang == "y" || ulang == "Y" || ulang == "n" || ulang == "N" {
			valid = true
		} else {
			fmt.Println("Jawaban tidak valid! Ketik y atau n.")
		}
	}

	if ulang == "n" || ulang == "N" {
		fmt.Println("Transaksi dibatalkan.")
		return
	}

	// Langkah 2: input nominal top-up & deteksi promo
	valid = false
	for !valid {
		fmt.Println("Pilih nominal top-up : ")
		fmt.Println("1. Rp20.000")
		fmt.Println("2. Rp50.000")
		fmt.Println("3. Rp100.000")
		fmt.Println("4. Rp200.000")
		fmt.Print("Masukan pilihan nominal top-up : ")
		fmt.Scanln(&pilihanNominal)

		if pilihanNominal == 1 {
			nominalTopup = 20000
			valid = true
		} else if pilihanNominal == 2 {
			nominalTopup = 50000
			valid = true
		} else if pilihanNominal == 3 {
			nominalTopup = 100000
			valid = true
		} else if pilihanNominal == 4 {
			nominalTopup = 200000
			valid = true
		} else {
			fmt.Println("Pilihan nominal top-up tidak valid! Silahkan ulangi transaksi")
		}
	}

	// Deteksi promo
	if nominalTopup >= 100000 {
		isPromo = true
	} else {
		isPromo = false
	}

	// Langkah 3: metode pembayaran
	valid = false
	for !valid {
		fmt.Println("Pilih metode pembayaran : ")
		fmt.Println("1. qris (Admin Rp1.000)")
		fmt.Println("2. tunai (Admin Rp2.000)")
		fmt.Print("Masukan pilihan metode pembayaran (qris/tunai) : ")
		fmt.Scanln(&pilihanBayar)

		if pilihanBayar == "qris" || pilihanBayar == "QRIS" || pilihanBayar == "Qris" {
			pilihanBayar = "qris"
			if isPromo {
				biayaAdmin = 0
			} else {
				biayaAdmin = 1000
			}
			valid = true
		} else if pilihanBayar == "tunai" || pilihanBayar == "TUNAI" || pilihanBayar == "Tunai" {
			pilihanBayar = "tunai"
			if isPromo {
				biayaAdmin = 0
			} else {
				biayaAdmin = 2000
			}
			valid = true
		} else {
			fmt.Println("Pilihan metode pembayaran tidak valid! Silahkan ulangi.")
		}
	}

	// Hitung total bayar & tampilkan detail transaksi
	totalBayar = nominalTopup + biayaAdmin

	fmt.Println("-- DETAIL TRANSAKSI --")
	fmt.Printf("Nominal Top-Up : Rp. %.0f\n", nominalTopup)
	if isPromo {
		fmt.Println("Status Promo   : Aktif (Gratis biaya admin)")
	} else {
		fmt.Println("Status Promo   : Tidak Aktif (Biaya admin berlaku)")
	}
	fmt.Printf("Biaya Admin    : Rp. %.0f\n", biayaAdmin)
	fmt.Printf("Total Bayar    : Rp. %.0f\n", totalBayar)

	// Proses pembayaran sesuai metode
	if pilihanBayar == "qris" {
		fmt.Printf("Silahkan pindai QRIS untuk melakukan pembayaran sebesar Rp. %.0f\n", totalBayar)
		fmt.Println("Pembayaran berhasil")
	} else {
		for {
			fmt.Printf("Silahkan masukan uang tunai sebesar Rp. %.0f : ", totalBayar)
			fmt.Scanln(&uangTunai)

			if uangTunai == totalBayar {
				fmt.Println("Pembayaran berhasil")
				break
			} else if uangTunai < totalBayar {
				fmt.Println("Uang tunai kurang! Silahkan ulangi pembayaran")
			} else {
				fmt.Println("Uang tunai melebihi total bayar! Masukkan uang pas.")
			}
		}
	}

	// Langkah 4: update saldo akhir & cetak struk
	saldoAkhir = saldoAwal + nominalTopup

	fmt.Println("==========================================")
	fmt.Println("   STRUK PEMBAYARAN TOP-UP E-MONEY MANDIRI")
	fmt.Println("==========================================")
	fmt.Println("Nomor Kartu    : ", nomorKartu)
	fmt.Printf("Saldo Awal     : Rp. %.0f\n", saldoAwal)
	fmt.Printf("Nominal Top-Up : Rp. %.0f\n", nominalTopup)
	fmt.Printf("Biaya Admin    : Rp. %.0f\n", biayaAdmin)
	fmt.Printf("Total Bayar    : Rp. %.0f\n", totalBayar)
	fmt.Println("Metode Bayar   : ", pilihanBayar)
	fmt.Println("==========================================")
	fmt.Printf("Saldo Akhir    : Rp. %.0f\n", saldoAkhir)
	fmt.Println("==========================================")
}
