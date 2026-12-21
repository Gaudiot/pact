package payment

import (
	"errors"
	"testing"

	user_repository "github.com/pact/core/database/repository/user"
	"github.com/pact/src/gateway"
	payment_gateway "github.com/pact/src/gateway/payment"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var (
	mockStudent = &user_repository.UserDTO{
		Id:    "userId",
		Name:  "name",
		Email: "name@email.com",
	}
)

func setupTest(t *testing.T) (
	*PaymentService,
	*user_repository.MockRepository,
	*payment_gateway.MockPaymentGateway,
	*gateway.MockEmailGateway,
) {
	t.Helper()

	mockUserRepository := new(user_repository.MockRepository)
	mockPaymentGateway := new(payment_gateway.MockPaymentGateway)
	mockEmailGateway := new(gateway.MockEmailGateway)

	sut := NewPaymentService(mockUserRepository, mockPaymentGateway, mockEmailGateway)

	return sut, mockUserRepository, mockPaymentGateway, mockEmailGateway
}

func TestCreatePix(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		sut, mockUserRepository, mockPaymentGateway, mockEmailGateway := setupTest(t)
		expected := &payment_gateway.PixPaymentResponse{
			Id:                  "pix-123",
			AmountInCents:       1000,
			PaymentCode:         "code",
			PaymentQRCodeBase64: "qrcode",
			CreatedAt:           "now",
			ExpiresAt:           "tomorrow",
		}
		mockUserRepository.On("GetByID", mock.Anything, mock.Anything).Return(mockStudent, nil).Once()
		mockPaymentGateway.On("CreatePixPayment", mock.Anything).Return(expected, nil).Once()
		mockEmailGateway.On("SendPixPaymentEmail", mock.Anything).Return(nil).Once()

		err := sut.CreatePix("userId", 1000)

		mockUserRepository.AssertExpectations(t)
		mockPaymentGateway.AssertExpectations(t)
		mockEmailGateway.AssertExpectations(t)

		if !errors.Is(err, nil) {
			t.Errorf(
				"got error %v, want %v",
				err,
				nil,
			)
		}
	})
	t.Run("User Repository Error", func(t *testing.T) {
		tests := []struct {
			testName      string
			expectedError error
		}{
			{
				"User Not Found",
				user_repository.ErrStudentNotFound,
			},
			{
				"Repository Internal Error",
				errors.New("internal_error"),
			},
		}

		for _, tt := range tests {
			t.Run(tt.testName, func(t *testing.T) {
				sut, mockUserRepository, mockPaymentGateway, mockEmailGateway := setupTest(t)
				mockUserRepository.On("GetByID", mock.Anything, mock.Anything).Return(nil, tt.expectedError).Once()

				err := sut.CreatePix("userId", 1000)

				require.ErrorIs(t, err, tt.expectedError)

				mockUserRepository.AssertExpectations(t)
				mockPaymentGateway.AssertNumberOfCalls(t, "CreatePixPayment", 0)
				mockEmailGateway.AssertNumberOfCalls(t, "SendPixPaymentEmail", 0)
			})
		}
	})
	t.Run("Invalid Amount", func(t *testing.T) {
		tests := []struct {
			testName      string
			amountInCents int
		}{
			{
				"zero value",
				0,
			},
			{
				"negative value",
				-1000,
			},
		}

		for _, tt := range tests {
			t.Run(tt.testName, func(t *testing.T) {
				sut, mockUserRepository, mockPaymentGateway, mockEmailGateway := setupTest(t)
				err := sut.CreatePix("userId", tt.amountInCents)

				require.ErrorIs(t, err, ErrInvalidAmount)

				mockUserRepository.AssertNumberOfCalls(t, "GetByID", 0)
				mockPaymentGateway.AssertNumberOfCalls(t, "CreatePixPayment", 0)
				mockEmailGateway.AssertNumberOfCalls(t, "SendPixPaymentEmail", 0)
			})
		}
	})
	t.Run("Payment Gateway Error", func(t *testing.T) {
		sut, mockUserRepository, mockPaymentGateway, mockEmailGateway := setupTest(t)
		expectedError := errors.New("payment_gateway_error")
		mockUserRepository.On("GetByID", mock.Anything, mock.Anything).Return(mockStudent, nil).Once()
		mockPaymentGateway.On("CreatePixPayment", mock.Anything).Return(nil, expectedError).Once()

		err := sut.CreatePix("userId", 1000)

		mockUserRepository.AssertExpectations(t)
		mockPaymentGateway.AssertExpectations(t)
		mockEmailGateway.AssertNumberOfCalls(t, "SendPixPaymentEmail", 0)

		if !errors.Is(err, expectedError) {
			t.Errorf(
				"got error %v, want %v",
				err,
				expectedError,
			)
		}
	})
	t.Run("Email Gateway Error", func(t *testing.T) {
		sut, mockUserRepository, mockPaymentGateway, mockEmailGateway := setupTest(t)
		expected := &payment_gateway.PixPaymentResponse{
			Id:                  "pix-123",
			AmountInCents:       1000,
			PaymentCode:         "code",
			PaymentQRCodeBase64: "qrcode",
			CreatedAt:           "now",
			ExpiresAt:           "tomorrow",
		}
		expectedError := errors.New("email_gateway_error")
		mockUserRepository.On("GetByID", mock.Anything, mock.Anything).Return(mockStudent, nil).Once()
		mockPaymentGateway.On("CreatePixPayment", mock.Anything).Return(expected, nil).Once()
		mockEmailGateway.On("SendPixPaymentEmail", mock.Anything).Return(expectedError).Once()

		err := sut.CreatePix("userId", 1000)

		mockUserRepository.AssertExpectations(t)
		mockPaymentGateway.AssertExpectations(t)
		mockEmailGateway.AssertExpectations(t)

		if !errors.Is(err, expectedError) {
			t.Errorf(
				"got error %v, want %v",
				err,
				expectedError,
			)
		}
	})
}

func TestCheckPixStatus(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		sut, _, mockPaymentGateway, _ := setupTest(t)

		mockPaymentGateway.On("CheckPixPaymentStatus", mock.Anything).Return(nil, nil)
		err := sut.CheckPixStatus("1")

		mockPaymentGateway.AssertExpectations(t)

		if !errors.Is(err, nil) {
			t.Errorf(
				"got error %v, want %v",
				err,
				nil,
			)
		}
	})
	t.Run("Payment Gateway Error", func(t *testing.T) {
		sut, _, mockPaymentGateway, _ := setupTest(t)
		expectedError := errors.New("payment_gateway_error")

		mockPaymentGateway.On("CheckPixPaymentStatus", mock.Anything).Return(nil, expectedError)
		err := sut.CheckPixStatus("1")

		mockPaymentGateway.AssertExpectations(t)

		if !errors.Is(err, expectedError) {
			t.Errorf(
				"got error %v, want %v",
				err,
				expectedError,
			)
		}
	})
}
