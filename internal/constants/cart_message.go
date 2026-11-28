package constants

import "github.com/golectro/order-service/internal/model"

var (
	CartFound = model.Message{
		"en": "Cart found successfully",
		"id": "Keranjang ditemukan dengan sukses",
	}
	CartCreated = model.Message{
		"en": "Cart created successfully",
		"id": "Keranjang berhasil dibuat",
	}
	ItemAddedToCart = model.Message{
		"en": "Item added to cart successfully",
		"id": "Item berhasil ditambahkan ke keranjang",
	}
	ItemUpdated = model.Message{
		"en": "Cart item updated successfully",
		"id": "Item keranjang berhasil diperbarui",
	}
	ItemRemovedFromCart = model.Message{
		"en": "Item removed from cart successfully",
		"id": "Item berhasil dihapus dari keranjang",
	}
)

var (
	CartNotFound = model.Message{
		"en": "Cart not found",
		"id": "Keranjang tidak ditemukan",
	}
	CartEmpty = model.Message{
		"en": "Cart is empty",
		"id": "Keranjang kosong",
	}
	CartActiveNotFound = model.Message{
		"en": "Active cart not found for user",
		"id": "Keranjang aktif tidak ditemukan untuk pengguna",
	}
	CartCreationFailed = model.Message{
		"en": "Failed to create cart",
		"id": "Gagal membuat keranjang",
	}
	InvalidRequestBody = model.Message{
		"en": "Invalid request body",
		"id": "Badan permintaan tidak valid",
	}
	ItemAdditionFailed = model.Message{
		"en": "Failed to add item to cart",
		"id": "Gagal menambahkan item ke keranjang",
	}
	ProductNotFound = model.Message{
		"en": "Product not found",
		"id": "Produk tidak ditemukan",
	}
	InsufficientProductQuantity = model.Message{
		"en": "Insufficient product quantity",
		"id": "Kuantitas produk tidak mencukupi",
	}
	CartClearFailed = model.Message{
		"en": "Failed to clear cart after order creation",
		"id": "Gagal membersihkan keranjang setelah pembuatan pesanan",
	}
	ItemUpdateFailed = model.Message{
		"en": "Failed to update cart item",
		"id": "Gagal memperbarui item keranjang",
	}
	ItemRetrievalFailed = model.Message{
		"en": "Failed to retrieve cart items",
		"id": "Gagal mengambil item keranjang",
	}
	ItemNotFound = model.Message{
		"en": "Cart item not found",
		"id": "Item keranjang tidak ditemukan",
	}
	ItemRemovalFailed = model.Message{
		"en": "Failed to remove item from cart",
		"id": "Gagal menghapus item dari keranjang",
	}
)
