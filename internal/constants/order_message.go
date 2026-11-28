package constants

import "github.com/golectro/order-service/internal/model"

var (
	OrderFound = model.Message{
		"en": "Orders found successfully",
		"id": "Pesanan ditemukan dengan sukses",
	}
	SuccessCreateOrder = model.Message{
		"en": "Order created successfully",
		"id": "Pesanan berhasil dibuat",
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
	InvalidOrderRequest = model.Message{
		"en": "Invalid order request",
		"id": "Permintaan pesanan tidak valid",
	}
	FailedCreateOrder = model.Message{
		"en": "Failed to create order",
		"id": "Gagal membuat pesanan",
	}
	AddressRetrievalFailed = model.Message{
		"en": "Failed to retrieve address",
		"id": "Gagal mengambil alamat",
	}
	AddressNotFound = model.Message{
		"en": "Address not found",
		"id": "Alamat tidak ditemukan",
	}
	FailedUpdateOrderStatus = model.Message{
		"en": "Failed to update order status",
		"id": "Gagal memperbarui status pesanan",
	}
	InvalidInvoiceID = model.Message{
		"en": "Invalid invoice ID",
		"id": "ID faktur tidak valid",
	}
)
