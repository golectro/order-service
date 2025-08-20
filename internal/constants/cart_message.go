package constants

import "golectro-order/internal/model"

var (
	CartFound = model.Message{
		"en": "Cart found successfully",
		"id": "Keranjang ditemukan dengan sukses",
	}
	CartCreated = model.Message{
		"en": "Cart created successfully",
		"id": "Keranjang berhasil dibuat",
	}
)

var (
	CartNotFound = model.Message{
		"en": "Cart not found",
		"id": "Keranjang tidak ditemukan",
	}
	CartCreationFailed = model.Message{
		"en": "Failed to create cart",
		"id": "Gagal membuat keranjang",
	}
)
