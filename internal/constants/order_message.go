package constants

import "golectro-order/internal/model"

var (
	OrderFound = model.Message{
		"en": "Orders found successfully",
		"id": "Pesanan ditemukan dengan sukses",
	}
)

var (
	OrderNotFound = model.Message{
		"en": "Order not found",
		"id": "Pesanan tidak ditemukan",
	}
	FailedGetOrder = model.Message{
		"en": "Failed to get order",
		"id": "Gagal mendapatkan pesanan",
	}
)
