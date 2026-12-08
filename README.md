# Matbaa — مطبعة

**Print shop order management system · من الاستلام إلى التسليم**

An Arabic (right-to-left) web system that runs a print shop's daily work. It tracks every order from the reception counter, through printing, to handover and payment. Each employee has a dashboard for their role, and every step is recorded with who did it and when.

**Live demo:** http://43.156.53.131:8001

## Try it

Every demo account uses the password **`123`**. On the login page, click an account to fill in the form.

| Username | Role |
|---|---|
| `admin` | Administrator (مدير النظام) |
| `mahmoud` | Administrator (مدير النظام) |
| `rana` | Reception (موظف الاستقبال) |
| `sami` | Printing (موظف التنفيذ) |
| `khaled` | Printing (موظف التنفيذ) |
| `heba` | Delivery & collection (موظف التسليم والتحصيل) |
| `nada` | Delivery & collection (موظف التسليم والتحصيل) |

The demo is public, so anyone can change its data.

## Features

- **Four role dashboards** for reception, printing, delivery & collection, and admin. Access is enforced on the server.
- **Order intake:** look up returning customers by phone, route the job in-house or to an outside printer, set the priority and specs, and attach a private file of up to 50 MB.
- **Order numbers** like `PR-2026-00042`. They restart every year in the shop's timezone and never repeat, even when orders are created at the same moment.
- **Guided workflow:** start → finish → receive → deliver. Each step locks the order row, so two employees can never act on the same job at once.
- **Timeline and durations:** every order shows who did each step and when, and how long each stage took.
- **Payment at delivery:** paid (bank, PalPay, Jawwal Pay or cash) or charged to the customer's account. Account orders can be settled later.
- **Admin dashboard:** live counters, average print time, slow jobs and work per employee.
- **Reports** by date range, with a right-to-left Excel export and a print/PDF view.
- **Search and filters** by order number, customer name, phone or description.
- **User management:** set roles, deactivate users (which signs them out immediately) and reset passwords.
- **Privacy by role:** reception and printing staff never receive payment data, and printing staff never see external orders.

## Tech stack

| | |
|---|---|
| Backend | Go 1.27 · [Laravel for Go](https://laravel.com/go/docs) |
| Database | PostgreSQL · `pg_trgm` |
| Frontend | Vue 3 · TypeScript · Inertia.js v3 · Tailwind CSS 4 |
| Excel export | excelize |
| Tests | Go `testing` with Laravel for Go's HTTP test client |

## Run it locally

You need Go 1.27+, Node.js 24+ and PostgreSQL.

```bash
git clone https://github.com/ALBaraa2/matbaa.git
cd matbaa
cp .env.example .env
npm install
```

In `.env`, set `DATABASE_URL` to your database and `ADMIN_PASSWORD` to the admin's password. Then run:

```bash
go run . key:generate
go run . migrate
go run . db:seed
npm run dev
```

Open http://localhost:8000.

- `db:seed` creates the `admin` user.
- When `APP_ENV=local`, it also creates the six demo staff accounts with the password `123`.

## Tests

```bash
go test ./...
npm run types:check
npm run check
```
