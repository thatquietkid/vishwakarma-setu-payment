package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/vishwakarma-setu-payment/config"
	"github.com/vishwakarma-setu-payment/models"
	// "github.com/vishwakarma-setu-payment/services" // Import services for the interface
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// --- MOCK OBJECTS FOR ERROR TESTING ---

// MockErrorGateway implements services.PaymentGateway but always returns errors
type MockErrorGateway struct{}

func (m *MockErrorGateway) CreateOrder(amount float64, currency string) (string, error) {
	return "", errors.New("simulated gateway error")
}
func (m *MockErrorGateway) VerifySignature(orderID, paymentID, signature string) bool {
	return false // Always fail verification
}
func (m *MockErrorGateway) TransferFunds(accountID string, amount float64) (string, error) {
	return "", errors.New("simulated bank transfer error")
}

// --- TEST SETUP ---

func setupPaymentTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "host=localhost user=vishwakarma_user password=password dbname=vishwakarma_payment_db port=5432 sslmode=disable TimeZone=Asia/Kolkata"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("Skipping integration test: failed to connect to db: %v", err)
		return nil
	}

	_ = db.Migrator().DropTable(&models.Transaction{})
	if err := db.AutoMigrate(&models.Transaction{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	config.DB = db
	return db
}

// --- 1. INITIATE PAYMENT TESTS ---

func TestInitiatePayment_Success(t *testing.T) {
	e := echo.New()
	setupPaymentTestDB(t)

	payload := `{"reference_id":"machine_123","reference_type":"sale","amount":50000}`
	req := httptest.NewRequest(http.MethodPost, "/api/payments/initiate", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := InitiatePayment(c); err != nil {
		t.Fatalf("handler error: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", rec.Code)
	}

	var resp map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if _, ok := resp["order_id"]; !ok {
		t.Error("response missing order_id")
	}
}

func TestInitiatePayment_InvalidJSON(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/payments/initiate", strings.NewReader("{bad_json"))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	InitiatePayment(c)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestInitiatePayment_GatewayError(t *testing.T) {
	e := echo.New()
	setupPaymentTestDB(t)

	// Swap the real mock gateway with the Error Gateway
	originalGateway := gateway
	gateway = &MockErrorGateway{}
	defer func() { gateway = originalGateway }() // Restore after test

	payload := `{"reference_id":"machine_123","reference_type":"sale","amount":50000}`
	req := httptest.NewRequest(http.MethodPost, "/api/payments/initiate", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	InitiatePayment(c)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 Internal Server Error, got %d", rec.Code)
	}
}

// --- 2. VERIFY PAYMENT TESTS ---

func TestVerifyPayment_Success(t *testing.T) {
	e := echo.New()
	db := setupPaymentTestDB(t)

	orderID := "order_test_123"
	tx := models.Transaction{
		ReferenceID:    "machine_xyz",
		Amount:         1000,
		GatewayOrderID: orderID,
		Status:         "created",
	}
	db.Create(&tx)

	payload := fmt.Sprintf(`{"order_id":"%s","payment_id":"pay_123","signature":"valid_sig"}`, orderID)
	req := httptest.NewRequest(http.MethodPost, "/api/payments/verify", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := VerifyPayment(c); err != nil {
		t.Fatalf("handler error: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", rec.Code)
	}

	var updatedTx models.Transaction
	db.First(&updatedTx, "gateway_order_id = ?", orderID)
	if updatedTx.Status != "captured_in_escrow" {
		t.Errorf("expected 'captured_in_escrow', got '%s'", updatedTx.Status)
	}
}

func TestVerifyPayment_InvalidSignature(t *testing.T) {
	e := echo.New()
	db := setupPaymentTestDB(t)

	orderID := "order_fail_sig"
	db.Create(&models.Transaction{GatewayOrderID: orderID, Status: "created"})

	// Use "fail" signature which the MockGateway explicitly rejects
	payload := fmt.Sprintf(`{"order_id":"%s","payment_id":"pay_123","signature":"fail"}`, orderID)
	req := httptest.NewRequest(http.MethodPost, "/api/payments/verify", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	VerifyPayment(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request (Invalid Sig), got %d", rec.Code)
	}
}

func TestVerifyPayment_TransactionNotFound(t *testing.T) {
	e := echo.New()
	setupPaymentTestDB(t) // Empty DB

	payload := `{"order_id":"order_ghost","payment_id":"pay_1","signature":"valid"}`
	req := httptest.NewRequest(http.MethodPost, "/api/payments/verify", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	VerifyPayment(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 Not Found, got %d", rec.Code)
	}
}

func TestVerifyPayment_InvalidJSON(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/payments/verify", strings.NewReader("{bad"))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	VerifyPayment(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

// --- 3. RELEASE ESCROW TESTS ---

func TestReleaseEscrow_Success(t *testing.T) {
	e := echo.New()
	db := setupPaymentTestDB(t)

	orderID := "order_release_ok"
	tx := models.Transaction{
		ID:             uuid.New(),
		ReferenceID:    "machine_sold",
		Amount:         10000,
		GatewayOrderID: orderID,
		Status:         "captured_in_escrow",
	}
	db.Create(&tx)

	payload := fmt.Sprintf(`{"order_id":"%s","seller_account_id":"acct_seller_123"}`, orderID)
	req := httptest.NewRequest(http.MethodPost, "/api/payments/release", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := ReleaseEscrow(c); err != nil {
		t.Fatalf("handler error: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", rec.Code)
	}

	var updatedTx models.Transaction
	db.First(&updatedTx, "gateway_order_id = ?", orderID)
	if updatedTx.Status != "released" {
		t.Errorf("expected status 'released', got '%s'", updatedTx.Status)
	}
}

func TestReleaseEscrow_InvalidStatus(t *testing.T) {
	e := echo.New()
	db := setupPaymentTestDB(t)

	// Status is 'created', not 'captured_in_escrow'
	orderID := "order_too_early"
	db.Create(&models.Transaction{GatewayOrderID: orderID, Status: "created", Amount: 500})

	payload := fmt.Sprintf(`{"order_id":"%s","seller_account_id":"acct_1"}`, orderID)
	req := httptest.NewRequest(http.MethodPost, "/api/payments/release", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	ReleaseEscrow(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request, got %d", rec.Code)
	}
}

func TestReleaseEscrow_TransactionNotFound(t *testing.T) {
	e := echo.New()
	setupPaymentTestDB(t) // Empty DB

	payload := `{"order_id":"ghost_order","seller_account_id":"acct_1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/payments/release", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	ReleaseEscrow(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 Not Found, got %d", rec.Code)
	}
}

func TestReleaseEscrow_GatewayError(t *testing.T) {
	e := echo.New()
	db := setupPaymentTestDB(t)

	// Inject Error Gateway
	originalGateway := gateway
	gateway = &MockErrorGateway{}
	defer func() { gateway = originalGateway }()

	orderID := "order_gw_fail"
	tx := models.Transaction{
		GatewayOrderID: orderID,
		Status:         "captured_in_escrow",
		Amount:         1000,
	}
	db.Create(&tx)

	payload := fmt.Sprintf(`{"order_id":"%s","seller_account_id":"acct_1"}`, orderID)
	req := httptest.NewRequest(http.MethodPost, "/api/payments/release", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	ReleaseEscrow(c)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 Internal Server Error, got %d", rec.Code)
	}
}

func TestReleaseEscrow_InvalidJSON(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/payments/release", strings.NewReader("{bad"))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	ReleaseEscrow(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestInitiatePayment_DatabaseError(t *testing.T) {
	e := echo.New()
	db := setupPaymentTestDB(t)

	// 1. Get the underlying sql.DB and CLOSE it to force a connection error
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get underlying db: %v", err)
	}
	sqlDB.Close()

	// 2. Prepare Request
	payload := `{"reference_id":"machine_123","reference_type":"sale","amount":50000}`
	req := httptest.NewRequest(http.MethodPost, "/api/payments/initiate", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	// 3. Execute Handler
	// The Gateway call will succeed, but config.DB.Create(&tx) will fail because the DB is closed.
	InitiatePayment(c)

	// 4. Assert 500 Error
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 Internal Server Error, got %d", rec.Code)
	}
	
	var resp map[string]string
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["error"] != "Database error" {
		t.Errorf("expected error message 'Database error', got '%s'", resp["error"])
	}
}