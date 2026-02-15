package main

import (
	"fmt"
	"produk-management/entity"
	"produk-management/repo"
	"produk-management/service"
)

func main() {
	fmt.Println("Produk Management Service")
	defer func ()  {
		cek := recover()
		if cek != nil {
			fmt.Println("Error terjadi:", cek)
		}
		fmt.Println("Aplikasi selesai dijalankan.")
	}()

	repo := repo.NewProductRepo()
	service := service.NewProductService(repo)

	for{
		fmt.Println("=== Produk Management ===")
		fmt.Println("1. Tambah Produk")
		fmt.Println("2. Lihat Semua Produk")
		fmt.Println("3. Cari Produk")
		fmt.Println("4. Update Produk")
		fmt.Println("5. Hapus Produk")
		fmt.Println("6. Keluar")
		
		var pilih int
		fmt.Print("Pilih menu: ")
		_, err := fmt.Scanln(&pilih)
		if err != nil {
			fmt.Println("Input tidak valid. Silakan coba lagi.")
			continue
		}

		switch pilih{
		case 1:
			var name string
			var price, stock int
			fmt.Print("Masukkan nama produk: ")
			fmt.Scanln(&name)
			fmt.Print("Masukkan harga produk: ")
			fmt.Scanln(&price)
			fmt.Print("Masukkan stok produk: ")
			fmt.Scanln(&stock)
			prd, err := service.AddProduct(entity.Product{
				Name:  name,
				Price: price,
				Stock: stock,
			})
			if err != nil {
				fmt.Println("Error menambahkan produk:", err)
				break
			} 
			fmt.Println("Produk berhasil ditambahkan:", prd)
		case 2:
			data := service.GetAll()
			if len(data) == 0 {
				fmt.Println("Tidak ada product")
				break
			}
			for _, v := range data {
				fmt.Println(v)
			}
		case 3:
			var id int
			fmt.Println("Masukan ID Produk yang dicari: ")
			fmt.Scanln(&id)
			isi, err := service.GetByID(id)
			if err != nil {
				fmt.Println("Error:", err)
				break
			}
			fmt.Println("Produk ditemukan:", *isi)
		
		case 4:
			var id int
			var name string
			var price, stock int
			fmt.Print("Masukkan ID produk yang akan diupdate: ")
			fmt.Scanln(&id)
			fmt.Print("Masukkan nama produk baru: ")
			fmt.Scanln(&name)
			fmt.Print("Masukkan harga produk baru: ")
			fmt.Scanln(&price)
			fmt.Print("Masukkan stok produk baru: ")
			fmt.Scanln(&stock)
			prd, err := service.UpdateProduct(entity.Product{
				ID:    id,
				Name:  name,
				Price: price,
				Stock: stock,
			})
			if err != nil {
				fmt.Println("Error mengupdate produk:", err)
				break
			} 
			fmt.Println("Produk berhasil diupdate:", prd)
		case 5:
			var id int
			fmt.Print("Masukkan ID produk yang akan dihapus: ")
			fmt.Scanln(&id)
			err := service.DeleteProduct(id)
			if err != nil {
				fmt.Println("Error menghapus produk:", err)
				break
			}
			fmt.Println("Produk berhasil dihapus.")
		case 6:
			fmt.Println("Keluar dari aplikasi.")
			return
		default:
			fmt.Println("Pilihan tidak valid. Silakan coba lagi.")
	}
}
}