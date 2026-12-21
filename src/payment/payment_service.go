package payment

import (
	"context"
	"errors"
	"time"

	user_repository "github.com/pact/core/database/repository/user"
	"github.com/pact/src/gateway"
	payment_gateway "github.com/pact/src/gateway/payment"
)

var (
	ErrInvalidAmount  = errors.New("amount must be greater than zero")
	pixExpirationTime = time.Hour * 24 * 7
)

type PaymentService struct {
	userRepository user_repository.Interface
	paymentGateway payment_gateway.PaymentGateway
	emailGateway   gateway.EmailGateway
}

func NewPaymentService(userRepository user_repository.Interface, paymentGateway payment_gateway.PaymentGateway, emailGateway gateway.EmailGateway) *PaymentService {
	return &PaymentService{
		userRepository,
		paymentGateway,
		emailGateway,
	}
}

func (ps *PaymentService) CreatePix(userId string, amountInCents int) error {
	if amountInCents <= 0 {
		return ErrInvalidAmount
	}
	ctx := context.Background()

	student, err := ps.userRepository.GetByID(ctx, userId)
	if err != nil {
		return err
	}

	pixResponse, err := ps.paymentGateway.CreatePixPayment(&payment_gateway.PixPaymentRequest{
		AmountInCents:    amountInCents,
		ExpiresInSeconds: int(pixExpirationTime.Seconds()),
	})
	if err != nil {
		return err
	}

	err = ps.emailGateway.SendPixPaymentEmail(&gateway.PixSendPixPaymentEmailArgs{
		UserName:       student.Name,
		AmountInCents:  pixResponse.AmountInCents,
		CompanyName:    "CTCL",
		ExpirationDate: time.Now().Add(pixExpirationTime),
		PixCode:        pixResponse.PaymentCode,
		PixQRCode:      pixResponse.PaymentQRCodeBase64,
		ReceiverEmail:  student.Email,
	})
	if err != nil {
		return err
	}

	return nil
}

func (ps *PaymentService) CheckPixStatus(id string) error {
	_, err := ps.paymentGateway.CheckPixPaymentStatus(&payment_gateway.CheckPixPaymentStatusRequest{Id: id})

	return err
}
