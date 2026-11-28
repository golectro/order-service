package kafka_test

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"sync"
	"testing"

	"github.com/golectro/order-service/internal/delivery/grpc/client"
	pb "github.com/golectro/order-service/internal/delivery/grpc/proto/product"
	"github.com/golectro/order-service/internal/delivery/kafka"
	"github.com/golectro/order-service/internal/entity"
	"github.com/golectro/order-service/internal/migrations"
	"github.com/golectro/order-service/internal/repository"
	"github.com/golectro/order-service/internal/usecase"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"google.golang.org/grpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Integration tests run against a real MySQL database and an in-process fake of the Product gRPC service.
// Set ORDER_TEST_DATABASE_DSN, e.g.
//
//	root:root@tcp(localhost:3306)/order_test?charset=utf8mb4&parseTime=True&loc=Local
//
// Without it, these tests are skipped.
const dsnEnv = "ORDER_TEST_DATABASE_DSN"

func quietLogger() *logrus.Logger {
	l := logrus.New()
	l.SetOutput(io.Discard)
	return l
}

func setupDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv(dsnEnv)
	if dsn == "" {
		t.Skipf("%s not set; skipping database test", dsnEnv)
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}
	if err := migrations.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	for _, table := range []string{"shipments", "order_items", "orders"} {
		if err := db.Exec("DELETE FROM " + table).Error; err != nil {
			t.Fatalf("clean %s: %v", table, err)
		}
	}
	sqlDB, _ := db.DB()
	t.Cleanup(func() { _ = sqlDB.Close() })
	return db
}

// fakeProductService records every DecreaseQuantityByIds call it receives.
type fakeProductService struct {
	pb.UnimplementedProductServiceServer
	mu    sync.Mutex
	calls [][]*pb.DecreaseQuantityItem
}

func (f *fakeProductService) DecreaseQuantityByIds(_ context.Context, req *pb.DecreaseQuantityByIdsRequest) (*pb.DecreaseQuantityByIdsResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, req.GetItems())
	return &pb.DecreaseQuantityByIdsResponse{}, nil
}

func (f *fakeProductService) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

// newHandler wires the real Kafka handler, order use case, and Product gRPC client to the fake product service.
func newHandler(t *testing.T, db *gorm.DB) (*kafka.KafkaHandler, *usecase.OrderUsecase, *fakeProductService) {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	fake := &fakeProductService{}
	server := grpc.NewServer()
	pb.RegisterProductServiceServer(server, fake)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(server.Stop)

	log := quietLogger()
	v := viper.New()
	v.Set("GRPC_PRODUCT_SERVICE", lis.Addr().String())
	productClient := client.NewProductClient(log, v)
	if productClient == nil {
		t.Fatal("could not create product client")
	}

	orderUC := usecase.NewOrderUsecase(db, log, validator.New(), repository.NewOrderRepository(log))
	return kafka.NewKafkaHandler(log, orderUC, productClient), orderUC, fake
}

// createOrder stores a pending order with two items and returns its ID and items.
func createOrder(t *testing.T, db *gorm.DB) (uuid.UUID, []entity.OrderItem) {
	t.Helper()
	orderID := uuid.New()
	items := []entity.OrderItem{
		{ID: uuid.New(), OrderID: orderID, ProductID: uuid.New(), Quantity: 2, Price: 1_500_000},
		{ID: uuid.New(), OrderID: orderID, ProductID: uuid.New(), Quantity: 1, Price: 350_000},
	}
	order := &entity.Order{ID: orderID, UserID: uuid.New(), Status: entity.OrderStatusPending, TotalAmount: 3_350_000, OrderItems: items}
	if err := db.Omit("Shipment").Create(order).Error; err != nil {
		t.Fatalf("create order: %v", err)
	}
	return orderID, items
}

func event(t *testing.T, orderID uuid.UUID, status string) []byte {
	t.Helper()
	body, err := json.Marshal(kafka.PaymentEvent{InvoiceID: uuid.NewString(), OrderID: orderID.String(), Status: status, Amount: 3_350_000})
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	return body
}

func orderStatus(t *testing.T, db *gorm.DB, orderID uuid.UUID) entity.OrderStatus {
	t.Helper()
	var order entity.Order
	if err := db.First(&order, "id = ?", orderID).Error; err != nil {
		t.Fatalf("load order: %v", err)
	}
	return order.Status
}

func TestPaymentEvent_PaidReducesStockOnce(t *testing.T) {
	db := setupDB(t)
	handler, _, products := newHandler(t, db)
	orderID, items := createOrder(t, db)
	ctx := context.Background()

	handler.HandlePaymentEvent(ctx, event(t, orderID, "PAID"))
	if products.callCount() != 1 {
		t.Fatalf("DecreaseQuantityByIds called %d times after PAID, want 1", products.callCount())
	}
	got := map[string]int32{}
	for _, item := range products.calls[0] {
		got[item.GetProductId()] = item.GetQuantity()
	}
	for _, item := range items {
		if got[item.ProductID.String()] != int32(item.Quantity) {
			t.Errorf("product %s decreased by %d, want %d", item.ProductID, got[item.ProductID.String()], item.Quantity)
		}
	}
	if s := orderStatus(t, db, orderID); s != entity.OrderStatusPaid {
		t.Errorf("order status = %s, want PAID", s)
	}

	// Kafka redelivery, Xendit's later SETTLED, and a late EXPIRED must not touch stock or the paid status.
	for _, status := range []string{"PAID", "SETTLED", "EXPIRED"} {
		handler.HandlePaymentEvent(ctx, event(t, orderID, status))
	}
	if products.callCount() != 1 {
		t.Errorf("DecreaseQuantityByIds called %d times in total, want 1", products.callCount())
	}
	if s := orderStatus(t, db, orderID); s != entity.OrderStatusPaid {
		t.Errorf("order status = %s after later events, want PAID", s)
	}
}

// Some payment methods report SETTLED; it counts as paid even when no PAID event came first.
func TestPaymentEvent_SettledWithoutPaidReducesStockOnce(t *testing.T) {
	db := setupDB(t)
	handler, _, products := newHandler(t, db)
	orderID, _ := createOrder(t, db)
	ctx := context.Background()

	handler.HandlePaymentEvent(ctx, event(t, orderID, "SETTLED"))
	if products.callCount() != 1 {
		t.Fatalf("DecreaseQuantityByIds called %d times after SETTLED, want 1", products.callCount())
	}
	handler.HandlePaymentEvent(ctx, event(t, orderID, "PAID"))
	if products.callCount() != 1 {
		t.Errorf("DecreaseQuantityByIds called %d times after SETTLED then PAID, want 1", products.callCount())
	}
}

func TestPaymentEvent_ExpiredDoesNotReduceStock(t *testing.T) {
	db := setupDB(t)
	handler, _, products := newHandler(t, db)
	orderID, _ := createOrder(t, db)

	handler.HandlePaymentEvent(context.Background(), event(t, orderID, "EXPIRED"))

	if products.callCount() != 0 {
		t.Errorf("DecreaseQuantityByIds called %d times for an expired invoice, want 0", products.callCount())
	}
	if s := orderStatus(t, db, orderID); s != "EXPIRED" {
		t.Errorf("order status = %s, want EXPIRED", s)
	}
}

// Two consumers handling the same PAID event at once: only one may see the order become paid.
func TestUpdateOrderStatus_ConcurrentPaidEventsBecomePaidOnce(t *testing.T) {
	db := setupDB(t)
	_, orderUC, _ := newHandler(t, db)
	orderID, _ := createOrder(t, db)

	const workers = 10
	var (
		wg         sync.WaitGroup
		mu         sync.Mutex
		becamePaid int
		errs       []error
	)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			paid, err := orderUC.UpdateOrderStatus(context.Background(), orderID, "PAID", uuid.NewString())
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, err)
			}
			if paid {
				becamePaid++
			}
		}()
	}
	wg.Wait()

	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if becamePaid != 1 {
		t.Errorf("%d updates reported the order as newly paid, want exactly 1", becamePaid)
	}
}
