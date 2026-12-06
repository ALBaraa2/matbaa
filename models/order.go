package models

import (
	"cmp"
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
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
	Receiver   *User            `json:"receiver,omitzero" model:"belongs_to,foreign_key=received_for_delivery_by"`
	Deliverer  *User            `json:"deliverer,omitzero" model:"belongs_to,foreign_key=delivered_by"`
	Events     []OrderEvent     `json:"events,omitzero" model:"has_many"`
	Attachment *OrderAttachment `json:"attachment,omitzero" model:"has_one"`
}

// Orders are addressed by their number in URLs, like /orders/PR-2026-00001.
func (Order) RouteKeyName() string { return "number" }

// OrdersVisibleTo starts a query over the orders the user may see. External orders
// never pass through the printing staff, so operators don't see them...
func OrdersVisibleTo(user *User) *model.Builder[Order] {
	query := model.Query[Order]()
	if user.Role == Operator {
		query = query.WhereEq("print_location", Internal)
	}

	return query
}

// AwaitingSettlement narrows a query to delivered orders charged to the customer's
// account that nobody has settled yet.
func AwaitingSettlement(query *model.Builder[Order]) *model.Builder[Order] {
	return query.WhereEq("status", Delivered).WhereEq("account_status", OnAccount).WhereNull("settled_at")
}

// HideAccountFrom clears account and payment details, and their timeline entries,
// for roles that may not see them...
func (o *Order) HideAccountFrom(user *User) {
	if user.CanViewAccount() {
		return
	}

	o.AccountStatus = nil
	o.PaymentMethod = nil
	o.SettledAt = nil
	o.SettledBy = nil
	o.SettlementMethod = nil
	o.Events = slices.DeleteFunc(o.Events, func(e OrderEvent) bool {
		return e.Type == AccountRecorded || e.Type == AccountSettled
	})
}

// SortEvents puts the timeline oldest first, keeping stage order for events that share a moment.
func (o *Order) SortEvents() {
	slices.SortStableFunc(o.Events, func(a, b OrderEvent) int {
		return cmp.Or(a.At.Compare(b.At), cmp.Compare(slices.Index(eventOrder, a.Type), slices.Index(eventOrder, b.Type)))
	})
}

var eventOrder = []EventType{
	Created, Started, Completed, ReceivedForDelivery, ArrivedExternally, ReceivedExternally,
	ReadyExternally, DeliveredToCustomer, AccountRecorded, AccountSettled, CancelledByStaff,
}

// Durations are the time each stage took, in milliseconds, or nil while a stage is unfinished.
type Durations struct {
	ToPrinting        *int64 `json:"to_printing"`
	Printing          *int64 `json:"printing"`
	ToDeliveryClerk   *int64 `json:"to_delivery_clerk"`
	ToExternalReceipt *int64 `json:"to_external_receipt"`
	ToCustomer        *int64 `json:"to_customer"`
	Total             *int64 `json:"total"`
}

func (o *Order) Durations() Durations {
	durations := Durations{
		ToPrinting:      between(&o.CreatedAt, o.StartedAt),
		Printing:        between(o.StartedAt, o.CompletedAt),
		ToDeliveryClerk: between(o.CompletedAt, o.ReceivedForDeliveryAt),
		ToCustomer:      between(o.ReceivedForDeliveryAt, o.DeliveredAt),
		Total:           between(&o.CreatedAt, o.DeliveredAt),
	}
	if o.PrintLocation == External {
		durations.ToExternalReceipt = between(&o.CreatedAt, o.ReceivedForDeliveryAt)
	}

	return durations
}

func between(from, to *time.Time) *int64 {
	if from == nil || to == nil {
		return nil
	}
	ms := to.Sub(*from).Milliseconds()

	return &ms
}

func ViewOrder(order *Order) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.Role == Operator && order.PrintLocation == External {
			return auth.DenyAsNotFound()
		}

		return nil
	}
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

	User  *User  `json:"user,omitzero" model:"belongs_to"`
	Order *Order `json:"order,omitzero" model:"belongs_to"`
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

// Arabic labels for exports. The pages use the same words from resources/js/lib/labels.ts...

func (s OrderStatus) Label() string {
	return map[OrderStatus]string{
		Pending:         "بانتظار التنفيذ",
		InProgress:      "قيد التنفيذ",
		ExternalWaiting: "بانتظار وصول المطبوعات",
		ExternalArrived: "وصلت المطبوعات",
		Ready:           "جاهز للتسليم",
		Delivered:       "تم التسليم",
		Cancelled:       "ملغي",
	}[s]
}

func (p Priority) Label() string {
	if p == Urgent {
		return "مستعجل"
	}

	return "عادي"
}

func (l PrintLocation) Label() string {
	if l == External {
		return "طباعة خارجية"
	}

	return "طباعة داخلية"
}

func (a AccountStatus) Label() string {
	if a == OnAccount {
		return "مرحّل على الحساب"
	}

	return "تم الدفع"
}

func (m PaymentMethod) Label() string {
	return map[PaymentMethod]string{
		Bank:   "بنك",
		PalPay: "بال بي (PalPay)",
		Jawwal: "جوال باي (Jawwal Pay)",
		Cash:   "كاش (Cash)",
	}[m]
}
