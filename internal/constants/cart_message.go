package constants

import "golectro-order/internal/model"

var (
	CartFound = model.Message{
		"en": "Cart found successfully",
		"id": "Keranjang ditemukan dengan sukses",
	}
)

var (
	CartNotFound = model.Message{
		"en": "Cart not found",
		"id": "Keranjang tidak ditemukan",
	}
)
