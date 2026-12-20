# 08 — Inventory Service: موجودی و رزرو

## مدل دامنه
StockItem با ProductID شناخته می‌شود. OnHand موجودی واقعی، Reserved رزروشده و Available برابر تفاضل آن‌هاست. Catalog نام و قیمت محصول را می‌داند ولی Inventory به آن نیاز ندارد.

```text
Available = OnHand - Reserved
0 <= Reserved <= OnHand
```

Reservation با OrderID شناخته می‌شود و شامل Lineهای ProductID و Quantity است. وضعیت‌های Reserved، Rejected، Committed، Released دارد. یک سفارش نمی‌تواند دو رزرو مستقل ایجاد کند.

```mermaid
flowchart TD
    S[StockItem] --> H[OnHand]
    S --> R[Reserved]
    S --> A[Available computed]
    V[Reservation root] --> L[Reservation lines]
    V --> T[Status]
```

## رفتارهای StockItem
در `domain/stock.go`:

| متد | شرط | نتیجه |
|---|---|---|
| Reserve(q) | q مثبت و <= Available | Reserved += q |
| Release(q) | q مثبت و <= Reserved | Reserved -= q |
| Commit(q) | q مثبت و <= Reserved | Reserved -= q; OnHand -= q |

مثلاً ۱۰ عدد کالا داریم. رزرو ۳: OnHand=10، Reserved=3، Available=7. پرداخت موفق و Commit: OnHand=7، Reserved=0، Available=7. پرداخت ناموفق و Release: OnHand=10، Reserved=0، Available=10. رزرو با کاهش قطعی موجودی یکی نیست.

## مسیر کد

```text
services/inventory/internal/
├── domain/stock.go
├── domain/reservation.go
├── application/ports.go
├── application/service.go
└── adapters/
    ├── http/handler.go
    └── postgres/{repository.go,schema.sql}
```

`application.Service.Handle` نوع پیام را بررسی و `reserve` یا `finalize` را اجرا می‌کند. `ports.go` شامل Transaction interface است: گرفتن Stock، گرفتن Reservation، ذخیره و Enqueue. Adapter واقعی PostgreSQL آن را پیاده می‌کند. Application SQL نمی‌شناسد.

## Use Case رزرو مرحله به مرحله
۱. Consumer پیام `inventory.reserve.v1` را می‌خواند و Handle را صدا می‌زند.
۲. Repository تراکنش محلی باز می‌کند و message ID را در Inbox می‌نویسد. اگر تکراری باشد عملیات انجام نمی‌شود.
۳. روی OrderID قفل تراکنشی advisory می‌گیرد تا دو پیام منطقی همزمان برای یک سفارش اجرا نشوند.
۴. Application وجود Reservation قبلی را بررسی و آیتم‌های تکراری را تجمیع می‌کند. شناسه‌ها مرتب می‌شوند تا ترتیب قفل‌ها یکسان باشد.
۵. StockItemها از DB با `SELECT ... FOR UPDATE` خوانده و متد Reserve روی مدل‌ها اجرا می‌شود. هنوز هیچ تغییر Stock در DB ذخیره نشده است.
۶. اگر همه موفق باشند، Stockها ذخیره و Reservation ثبت می‌شود. اگر یکی ناکافی باشد هیچ Stock تغییر نمی‌کند و Reservation با Rejected ذخیره می‌شود.
۷. نتیجه در Outbox ذخیره، تراکنش Commit و سپس پیام RabbitMQ Ack می‌شود.

```mermaid
flowchart TD
    M[ReserveStock message] --> X[Inbox and local transaction]
    X --> L[Lock stock rows in sorted order]
    L --> V{All quantities available?}
    V -->|Yes| S[Save stocks and reservation]
    V -->|No| N[Save rejected reservation only]
    S --> Y[Outbox StockReserved]
    N --> Z[Outbox StockRejected]
    Y --> C[Commit then Ack]
    Z --> C
```

## چرا Race Condition فقط با Domain حل نمی‌شود؟
دو تراکنش ممکن است آخرین کالا را همزمان ببینند. `StockItem.Reserve()` در هر دو فرآیند به تنهایی درست است، اما بدون قفل DB ممکن است هر دو موفق شوند. قفل `FOR UPDATE` باعث می‌شود تراکنش دوم پس از اول وضعیت جدید را بخواند. قید CHECK دیتابیس نیز دفاع اضافی است. advisory lock برای جلوگیری از تداخل یک OrderID است؛ قفل سطرها از oversell بین سفارش‌های مختلف جلوگیری می‌کند. یکی جایگزین دیگری نیست.

## Commit و Release
Application ابتدا Reservation را بازیابی می‌کند، نه اینکه یک quantity دلخواه از پیام بپذیرد. از Lineهای رزرو برای تعیین مقدار استفاده می‌شود. در Commit، خروج قطعی کالا و در Release، آزاد شدن رزرو ثبت می‌شود. پیام تکراری هم‌نتیجه نباید دوباره موجودی را تغییر دهد. نهایی شدن با وضعیت متناقض خطای دائم است و به صف dead می‌رود.

## دیتابیس و مشاهده
`inventory_db` شامل `stock_items`, `reservations`, `reservation_items`, `inbox_messages`, `outbox_messages` است. بین `reservation_items.product_id` و جدول Catalog هیچ FK شبکه‌ای وجود ندارد. `GET /api/stock` برای نمایش آموزشی موجودی عمومی است.

```bash
curl -s http://localhost:8080/api/stock
docker compose exec -T postgres psql -U postgres -d inventory_db -c 'SELECT * FROM stock_items ORDER BY product_id;'
```

تست‌های `domain/stock_test.go` و `application/service_test.go` را بخوانید: مقدار نامعتبر، all-or-nothing، Commit تکراری و Release. انقضای رزرو و رزرو بلندمدت در نسخه آموزشی پیاده نشده‌اند.

فصل بعد: [[09-Order Service]].

---
بازگشت به [[00-شروع و فهرست]]
