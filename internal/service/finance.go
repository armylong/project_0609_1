package service

import (
	"erp-system_zzl/internal/model"
	"erp-system_zzl/internal/repository"
	"erp-system_zzl/pkg/utils"
)

type FinanceService struct {
	paymentRepo *repository.PaymentRepository
	receiptRepo *repository.ReceiptRepository
	accountRepo *repository.AccountRepository
	logRepo     *repository.OperationLogRepository
}

func NewFinanceService(
	paymentRepo *repository.PaymentRepository,
	receiptRepo *repository.ReceiptRepository,
	accountRepo *repository.AccountRepository,
	logRepo *repository.OperationLogRepository,
) *FinanceService {
	return &FinanceService{
		paymentRepo: paymentRepo,
		receiptRepo: receiptRepo,
		accountRepo: accountRepo,
		logRepo:     logRepo,
	}
}

func (s *FinanceService) CreatePayment(req *model.PaymentCreateRequest, operator string) (*model.Payment, error) {
	payment := &model.Payment{
		PaymentNo:       utils.GenerateOrderNo("PAY"),
		PaymentType:     req.PaymentType,
		RelatedID:       req.RelatedID,
		RelatedNo:       req.RelatedNo,
		CounterpartyType: req.CounterpartyType,
		CounterpartyID:   req.CounterpartyID,
		CounterpartyName: req.CounterpartyName,
		Amount:          req.Amount,
		PaymentMethod:   req.PaymentMethod,
		Status:          model.PaymentStatusPaid,
		Operator:        operator,
		Remark:          req.Remark,
	}

	if err := s.paymentRepo.Create(payment); err != nil {
		return nil, err
	}

	account := &model.Account{
		AccountType: model.AccountTypePayable,
		RelatedType: req.PaymentType,
		RelatedID:   req.RelatedID,
		Direction:   model.DirectionDebit,
		Amount:      req.Amount,
		Balance:     -req.Amount,
		Remark:      "付款: " + payment.PaymentNo,
	}
	s.accountRepo.Create(account)

	return payment, nil
}

func (s *FinanceService) GetPayment(id int64) (*model.Payment, error) {
	return s.paymentRepo.GetByID(id)
}

func (s *FinanceService) ListPayments(req *model.PaymentListRequest) ([]model.Payment, int64, error) {
	return s.paymentRepo.List(req)
}

func (s *FinanceService) CreateReceipt(req *model.ReceiptCreateRequest, operator string) (*model.Receipt, error) {
	receipt := &model.Receipt{
		ReceiptNo:       utils.GenerateOrderNo("REC"),
		ReceiptType:     req.ReceiptType,
		RelatedID:       req.RelatedID,
		RelatedNo:       req.RelatedNo,
		CounterpartyType: req.CounterpartyType,
		CounterpartyID:   req.CounterpartyID,
		CounterpartyName: req.CounterpartyName,
		Amount:          req.Amount,
		ReceiptMethod:   req.ReceiptMethod,
		Status:          model.ReceiptStatusReceived,
		Operator:        operator,
		Remark:          req.Remark,
	}

	if err := s.receiptRepo.Create(receipt); err != nil {
		return nil, err
	}

	account := &model.Account{
		AccountType: model.AccountTypeReceivable,
		RelatedType: req.ReceiptType,
		RelatedID:   req.RelatedID,
		Direction:   model.DirectionCredit,
		Amount:      req.Amount,
		Balance:     req.Amount,
		Remark:      "收款: " + receipt.ReceiptNo,
	}
	s.accountRepo.Create(account)

	return receipt, nil
}

func (s *FinanceService) GetReceipt(id int64) (*model.Receipt, error) {
	return s.receiptRepo.GetByID(id)
}

func (s *FinanceService) ListReceipts(req *model.ReceiptListRequest) ([]model.Receipt, int64, error) {
	return s.receiptRepo.List(req)
}

func (s *FinanceService) ListAccounts(req *model.AccountListRequest) ([]model.Account, int64, error) {
	return s.accountRepo.List(req)
}

func (s *FinanceService) GetFinanceReport() (*model.FinanceReport, error) {
	report := &model.FinanceReport{}

	payableBalance, _ := s.accountRepo.GetBalance(model.AccountTypePayable, "", 0)
	receivableBalance, _ := s.accountRepo.GetBalance(model.AccountTypeReceivable, "", 0)

	if payableBalance < 0 {
		report.TotalPayable = -payableBalance
		report.PendingPayable = -payableBalance
	}
	if receivableBalance > 0 {
		report.TotalReceivable = receivableBalance
		report.PendingReceivable = receivableBalance
	}

	return report, nil
}

func (s *FinanceService) CreateOperationLog(log *model.OperationLog) error {
	return s.logRepo.Create(log)
}

func (s *FinanceService) ListOperationLogs(req *model.OperationLogListRequest) ([]model.OperationLog, int64, error) {
	return s.logRepo.List(req)
}
