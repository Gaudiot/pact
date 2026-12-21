package payment_gateway

type stubImpl struct{}

func NewStub() Interface {
	return &stubImpl{}
}

func (s *stubImpl) CreatePixPayment(request *PixPaymentRequest) (*PixPaymentResponse, error) {
	return nil, nil
}

func (s *stubImpl) CheckPixPaymentStatus(request *CheckPixPaymentStatusRequest) (*CheckPixPaymentStatusResponse, error) {
	return nil, nil
}
