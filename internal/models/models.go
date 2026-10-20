package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type AccountType string

const (
	AccountTypeAsset     AccountType = "ASSET"
	AccountTypeLiability AccountType = "LIABILITY"
	AccountTypeEquity    AccountType = "EQUITY"
	AccountTypeRevenue   AccountType = "REVENUE"
	AccountTypeExpense   AccountType = "EXPENSE"
)

type TransactionStatus string

const (
	TransactionStatusDraft    TransactionStatus = "DRAFT"
	TransactionStatusPosted   TransactionStatus = "POSTED"
	TransactionStatusReversed TransactionStatus = "REVERSED"
)

type EntryType string

const (
	EntryTypeDebit  EntryType = "D"
	EntryTypeCredit EntryType = "C"
)

// Account model representing accounts table
type Account struct {
	ID            uint64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        *int64          `gorm:"column:user_id;index" json:"user_id,omitempty"`
	AccountType   AccountType     `gorm:"type:varchar(20);not null;index" json:"account_type"`
	AccountNumber string          `gorm:"type:varchar(50);uniqueIndex;not null" json:"account_number"`
	AccountName   string          `gorm:"type:varchar(255);not null" json:"account_name"`
	Balance       decimal.Decimal `gorm:"type:numeric(20,2);not null;default:0" json:"balance"`
	IsActive      bool            `gorm:"not null;default:true" json:"is_active"`
	CreatedAt     time.Time       `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time       `gorm:"not null;autoUpdateTime" json:"updated_at"`
}

func (Account) TableName() string {
	return "accounts"
}

// Transaction model representing transactions table
type Transaction struct {
	ID              uuid.UUID         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ReferenceNumber string            `gorm:"type:varchar(100);uniqueIndex;not null" json:"reference_number"`
	Description     string            `gorm:"type:text" json:"description"`
	TransactionDate time.Time         `gorm:"type:date;not null;index" json:"transaction_date"`
	Status          TransactionStatus `gorm:"type:varchar(20);not null;default:'DRAFT';index" json:"status"`
	CreatedBy       *int64            `gorm:"column:created_by;index" json:"created_by,omitempty"`
	CreatedAt       time.Time         `gorm:"not null;autoCreateTime" json:"created_at"`
	PostedAt        *time.Time        `gorm:"column:posted_at" json:"posted_at,omitempty"`
	Journals        []Journal         `gorm:"foreignKey:TransactionID" json:"journals,omitempty"`
}

func (Transaction) TableName() string {
	return "transactions"
}

// Journal model representing journals table
type Journal struct {
	ID            uint64          `gorm:"primaryKey;autoIncrement" json:"id"`
	AccountID     uint64          `gorm:"not null;index" json:"account_id"`
	Account       *Account        `gorm:"foreignKey:AccountID;constraint:OnDelete:RESTRICT" json:"account,omitempty"`
	TransactionID uuid.UUID       `gorm:"type:uuid;not null;index" json:"transaction_id"`
	Transaction   *Transaction    `gorm:"foreignKey:TransactionID;constraint:OnDelete:CASCADE" json:"transaction,omitempty"`
	EntryType     EntryType       `gorm:"type:char(1);not null" json:"entry_type"`
	Amount        decimal.Decimal `gorm:"type:numeric(20,2);not null" json:"amount"`
	CreatedAt     time.Time       `gorm:"not null;autoCreateTime" json:"created_at"`
}

func (Journal) TableName() string {
	return "journals"
}

// IdempotencyKey model representing idempotency_keys table
type IdempotencyKey struct {
	ID             uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	IdempotencyKey string       `gorm:"type:varchar(255);uniqueIndex;not null" json:"idempotency_key"`
	TransactionID  *uuid.UUID   `gorm:"type:uuid" json:"transaction_id,omitempty"`
	Transaction    *Transaction `gorm:"foreignKey:TransactionID;constraint:OnDelete:SET NULL" json:"transaction,omitempty"`
	RequestHash    *string      `gorm:"type:varchar(255)" json:"request_hash,omitempty"`
	CreatedAt      time.Time    `gorm:"not null;autoCreateTime" json:"created_at"`
}

func (IdempotencyKey) TableName() string {
	return "idempotency_keys"
}
