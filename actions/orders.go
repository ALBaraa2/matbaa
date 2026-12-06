package actions

import (
	"context"
	"crypto/rand"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type NewOrder struct {
	CustomerName  string
	Phone         string
	Description   string
	Priority      models.Priority
	PrintLocation models.PrintLocation
	PrintType     models.PrintType
	PaperType     string
	Pages         int64
	Copies        int64
	Specs         string
	Notes         string
	Attachment    *web.Upload
}

func CreateOrder(ctx context.Context, creator *models.User, input NewOrder) (models.Order, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Order, error) {
		customer, err := saveCustomer(ctx, input.CustomerName, input.Phone)
		if err != nil {
			return models.Order{}, err
		}

		number, err := takeOrderNumber(ctx)
		if err != nil {
			return models.Order{}, err
		}

		order := models.Order{
			Number:        number,
			CustomerID:    customer.ID,
			Description:   input.Description,
			Priority:      input.Priority,
			PrintLocation: input.PrintLocation,
			PrintType:     input.PrintType,
			PaperType:     input.PaperType,
			Pages:         input.Pages,
			Copies:        input.Copies,
			Specs:         input.Specs,
			Notes:         input.Notes,
			Status:        models.Pending,
			CreatedBy:     creator.ID,
		}
		if input.PrintLocation == models.External {
			order.Status = models.ExternalWaiting
		}
		if err := model.Create(ctx, &order); err != nil {
			return models.Order{}, fmt.Errorf("create order: %w", err)
		}

		if err := recordEvent(ctx, &order, creator, models.Created, nil); err != nil {
			return models.Order{}, err
		}

		if input.Attachment != nil {
			if err := attachFile(ctx, &order, creator, input.Attachment); err != nil {
				return models.Order{}, err
			}
		}

		return order, nil
	})
}

// NextOrderNumber previews the number the next order will get. Another receptionist
// may take it first, so the saved order can end up with a later one...
func NextOrderNumber(ctx context.Context) (string, error) {
	year := localYear(ctx)
	next, err := db.SelectOne[int64](ctx,
		"select coalesce((select last_number from order_number_sequences where year = ?), 0) + 1", year)
	if err != nil {
		return "", fmt.Errorf("preview order number: %w", err)
	}

	return formatOrderNumber(year, next), nil
}

func saveCustomer(ctx context.Context, name, phone string) (models.Customer, error) {
	customer, err := model.Query[models.Customer]().WhereEq("phone", phone).First(ctx)
	if db.IsNotFound(err) {
		customer = models.Customer{Name: name, Phone: phone}
		if err := model.Create(ctx, &customer); err != nil {
			return customer, fmt.Errorf("create customer: %w", err)
		}

		return customer, nil
	}
	if err != nil {
		return customer, fmt.Errorf("find customer: %w", err)
	}

	if customer.Name != name {
		if err := model.Update(ctx, &customer, db.Values{"name": name}); err != nil {
			return customer, fmt.Errorf("rename customer: %w", err)
		}
	}

	return customer, nil
}

// takeOrderNumber increments this year's counter in one statement, so two orders
// saved at the same moment never share a number...
func takeOrderNumber(ctx context.Context) (string, error) {
	year := localYear(ctx)
	number, err := db.SelectOne[int64](ctx, `
		insert into order_number_sequences (year, last_number) values (?, 1)
		on conflict (year) do update set last_number = order_number_sequences.last_number + 1
		returning last_number`, year)
	if err != nil {
		return "", fmt.Errorf("take order number: %w", err)
	}

	return formatOrderNumber(year, number), nil
}

func formatOrderNumber(year int, number int64) string {
	return fmt.Sprintf("PR-%d-%05d", year, number)
}

func localYear(ctx context.Context) int {
	return date.Now(ctx).In(services.From(ctx).Timezone).Year()
}

func recordEvent(ctx context.Context, order *models.Order, user *models.User, kind models.EventType, details *models.EventDetails) error {
	event := models.OrderEvent{OrderID: order.ID, Type: kind, UserID: user.ID, At: date.Now(ctx)}
	if details != nil {
		event.Details = new(db.NewJSON(*details))
	}
	if err := model.Create(ctx, &event); err != nil {
		return fmt.Errorf("record %s event: %w", kind, err)
	}

	return nil
}

// attachFile stores the upload under a random name; the customer's own filename is
// only kept as a label for downloads...
func attachFile(ctx context.Context, order *models.Order, uploader *models.User, upload *web.Upload) error {
	name := rand.Text()
	if ext := upload.Extension(); ext != "" {
		name += "." + ext
	}

	path, err := upload.StoreAs(ctx, storage.From(ctx), "orders/"+order.Number, name)
	if err != nil {
		return fmt.Errorf("store attachment: %w", err)
	}

	attachment := models.OrderAttachment{
		OrderID:      order.ID,
		OriginalName: upload.Name,
		Path:         path,
		Mime:         upload.ContentType(),
		Size:         upload.Size,
		UploadedBy:   uploader.ID,
	}
	if err := model.Create(ctx, &attachment); err != nil {
		return fmt.Errorf("save attachment: %w", err)
	}

	return nil
}
