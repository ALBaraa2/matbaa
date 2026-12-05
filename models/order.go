package models

import (
	"time"

	"go.laravel.com/db"
)

type OrderStatus string

const (
	Pending         OrderStatus = "pending"
	InProgress      OrderStatus = "in_progress"
	ExternalWaiting OrderStatus = "external_waiting"
	ExternalArrived OrderStatus = "external_arrived"
	Ready           OrderStatus = "ready"
	Delivered       OrderStatus = "delivered"
	Cancelled       OrderStatus = "cancelled"
)

type Priority string

const (
	Normal Priority = "normal"
	Urgent Priority = "urgent"
)

type PrintLocation string

const (
	Internal PrintLocation = "internal"
	External PrintLocation = "external"
)

type PrintType string

const (
	BlackAndWhite PrintType = "bw"
	Color         PrintType = "color"
	Binding       PrintType = "binding"
	OtherPrint    PrintType = "other"
)

type AccountStatus string

const (
	Paid      AccountStatus = "paid"
	OnAccount AccountStatus = "on_account"
)

type PaymentMethod string

const (
	Bank   PaymentMethod = "bank"
	PalPay PaymentMethod = "palpay"
	Jawwal PaymentMethod = "jawwal"
	Cash   PaymentMethod = "cash"
)

type Order struct {
	ID            int64         `json:"id"`
	Number        string        `json:"number"`
	CustomerID    int64         `json:"customer_id"`
	Description   string        `json:"description"`
	Priority      Priority      `json:"priority"`
	PrintLocation PrintLocation `json:"print_location"`
	PrintType     PrintType     `json:"print_type"`
	PaperType     string        `json:"paper_type"`
	Pages         int64         `json:"pages"`
	Copies        int64         `json:"copies"`
	Specs         string        `json:"specs"`
	Notes         string        `json:"notes"`
	Status        OrderStatus   `json:"status"`

	CreatedBy             int64      `json:"created_by"`
	OperatorID            *int64     `json:"operator_id"`
	StartedAt             *time.Time `json:"started_at"`
	CompletedAt           *time.Time `json:"completed_at"`
	ExternalArrivedAt     *time.Time `json:"external_arrived_at"`
	ExternalArrivedBy     *int64     `json:"external_arrived_by"`
	ReceivedForDeliveryAt *time.Time `json:"received_for_delivery_at"`
	ReceivedForDeliveryBy *int64     `json:"received_for_delivery_by"`
	DeliveredAt           *time.Time `json:"delivered_at"`
	DeliveredBy           *int64     `json:"delivered_by"`

	AccountStatus    *AccountStatus `json:"account_status"`
	PaymentMethod    *PaymentMethod `json:"payment_method"`
	SettledAt        *time.Time     `json:"settled_at"`
	SettledBy        *int64         `json:"settled_by"`
	SettlementMethod *PaymentMethod `json:"settlement_method"`

	CancelledAt *time.Time `json:"cancelled_at"`
	CancelledBy *int64     `json:"cancelled_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Customer   *Customer        `json:"customer,omitzero" model:"belongs_to"`
	Creator    *User            `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
	Operator   *User            `json:"operator,omitzero" model:"belongs_to"`
	Events     []OrderEvent     `json:"events,omitzero" model:"has_many"`
	Attachment *OrderAttachment `json:"attachment,omitzero" model:"has_one"`
}

type EventType string

const (
	Created             EventType = "created"
	Started             EventType = "started"
	Completed           EventType = "completed"
	ReceivedForDelivery EventType = "received_for_delivery"
	ArrivedExternally   EventType = "external_arrived"
	ReceivedExternally  EventType = "external_received"
	ReadyExternally     EventType = "external_ready"
	DeliveredToCustomer EventType = "delivered"
	AccountRecorded     EventType = "account_recorded"
	AccountSettled      EventType = "account_settled"
	CancelledByStaff    EventType = "cancelled"
)

type EventDetails struct {
	AccountStatus *AccountStatus `json:"account_status,omitempty"`
	PaymentMethod *PaymentMethod `json:"payment_method,omitempty"`
}

// OrderEvent is one step on an order's timeline. Rows are only ever appended...
type OrderEvent struct {
	ID      int64                  `json:"id"`
	OrderID int64                  `json:"order_id"`
	Type    EventType              `json:"type"`
	UserID  int64                  `json:"user_id"`
	At      time.Time              `json:"at"`
	Details *db.JSON[EventDetails] `json:"details"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

type OrderAttachment struct {
	ID           int64     `json:"id"`
	OrderID      int64     `json:"order_id"`
	OriginalName string    `json:"original_name"`
	Path         string    `json:"-"`
	Mime         string    `json:"mime"`
	Size         int64     `json:"size"`
	UploadedBy   int64     `json:"uploaded_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
