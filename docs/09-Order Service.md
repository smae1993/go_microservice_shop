# 09 — Order Service: طراحی کامل هسته سفارش

## چرا این سرویس مرکزی است؟
Ordering مالک وضعیت سفارش و Snapshot قیمت است. این سرویس تعیین می‌کند سفارش چه زمانی Confirmed یا Cancelled است. Inventory درباره ظرفیت موجودی تصمیم می‌گیرد و Payment درباره نتیجه پرداخت. Order از آن‌ها درخواست می‌کند و نتیجه را هماهنگ می‌کند؛ خودش موجودی را تغییر نمی‌دهد و رمز کاربر یا شماره کارت ندارد.

## پوشه‌بندی دقیق

```text
services/order/
├── cmd/server/main.go
└── internal/
    ├── domain/
    │   ├── order.go
    │   ├── events.go
    │   └── order_test.go
    ├── application/
    │   ├── ports.go
    │   ├── place_order.go
    │   ├── checkout_saga.go
    │   └── service_test.go
    └── adapters/
        ├── http/handler.go
        ├── catalog/client.go
        └── postgres/{repository.go,schema.sql}
```

Domain را عمداً در یک فایل اصلی جمع کردیم تا برای ارائه کمتر بین فایل‌ها جابه‌جا شوید. جدا کردن Money، Item و Status در فایل‌های مستقل با افزایش پیچیدگی قابل انجام است.

## مدل Order و قواعد

```mermaid
flowchart TD
    O[Order Aggregate Root] --> ID[OrderID / CustomerID]
    O --> IT[Items: product ID, name, price, quantity]
    O --> T[Total Money]
    O --> ST[Status / paymentReady / reason]
    O --> E[Local domain events]
```

`NewMoney` مقدار منفی را نمی‌پذیرد. `NewItem` شناسه، نام، تعداد و overflow حاصل‌ضرب قیمت را کنترل می‌کند. `NewOrder` سفارش خالی، آیتم نامعتبر، ProductID تکراری و overflow جمع را رد می‌کند. `Total` از Itemها محاسبه می‌شود. `Items()` کپی می‌دهد. OrderItem در این مدل مستقل از Order نیست.

State Machine:

```mermaid
stateDiagram-v2
    [*] --> pending_stock: Place
    pending_stock --> awaiting_payment: StockReserved
    pending_stock --> cancelled: StockRejected
    awaiting_payment --> committing_stock: PaymentSucceeded
    awaiting_payment --> cancelling: PaymentFailed
    committing_stock --> confirmed: StockCommitted
    cancelling --> cancelled: StockReleased
    confirmed --> [*]
    cancelled --> [*]
```

`payment_ready` یک flag برای آماده بودن پرداخت است، نه یک وضعیت مستقل. Order ممکن است AwaitingPayment باشد در حالی که Payment هنوز ساخته نشده. `MarkPaid(amount)` فقط مبلغ برابر Total را می‌پذیرد. `Confirm()` تنها در CommittingStock مجاز است. در این مدل پایان Cancelled یا Confirmed دیگر تغییر وضعیت نمی‌دهد.

## Use Case Place: کدخوانی دقیق
فایل `application/place_order.go` را باز کنید. ورودی `Input` لیست ProductID و Quantity است. شناسه کاربر جدا از هدر معتبر Gateway می‌آید. قیمت ورودی از کاربر پذیرفته نمی‌شود.

۱. `normalize` تعداد آیتم‌ها (حداکثر ۲۰)، شناسه‌ها و quantity (۱ تا ۱۰۰ برای هر محصول) را اعتبارسنجی و تجمیع می‌کند. مرتب کردن ProductID باعث می‌شود hash درخواست پایدار باشد.
۲. JSON استانداردشده با SHA256 hash می‌شود. `Idempotency-Key` به همراه CustomerID و hash در Repository بررسی می‌شود. اگر قبلاً همان درخواست ثبت شده، نتیجه قبلی بدون مراجعه به Catalog برمی‌گردد؛ استفاده از همان key با محتوای متفاوت Conflict است.
۳. برای هر ProductID از `CatalogReader.GetProduct` قیمت جاری و Active گرفته می‌شود. این Port از طریق gRPC پیاده می‌شود. Timeout هر RPC سه ثانیه است. برای فروشگاه بزرگ‌تر بهتر است batch RPC و deadline کل درخواست طراحی شود.
۴. `NewMoney` و `NewItem` از snapshot معتبر ساخته می‌شوند؛ `NewOrder` مبلغ کل را تعیین می‌کند و Domain Event OrderPlaced تولید می‌کند.
۵. پیام `Reserve` با مقصد inventory از قرارداد events ساخته می‌شود. Message ID برای یک مرحله منطقی سفارش ثابت است.
۶. `Repository.Create` با یک تراکنش SQL سفارش، آیتم‌ها، event داخلی و Outbox را ذخیره می‌کند. قید یکتایی `(customer_id, request_key)` نیز جلوی race دو درخواست ثبت تکراری را می‌گیرد.
۷. `View` یک DTO برای پاسخ است و HTTP Handler کد 202 می‌دهد.

## مثال ورودی و خروجی

```json
{"items":[{"product_id":"mouse","quantity":2},{"product_id":"keyboard","quantity":1}]}
```

نتیجه اولیه ممکن است چنین باشد (ID نمونه است):

```json
{"id":"order-example","status":"pending_stock","total":22000000,"payment_ready":false,"items":[{"product_id":"keyboard","name":"کیبورد مکانیکی","unit_price":12000000,"quantity":1},{"product_id":"mouse","name":"ماوس بی‌سیم","unit_price":5000000,"quantity":2}]}
```

۲۲ میلیون ریال برابر ۲.۲ میلیون تومان است. UI با Polling وضعیت جدید می‌گیرد.

## Repository و بازسازی مدل
در `adapters/postgres/repository.go`، `load` ابتدا Order و سپس Items را از DB می‌خواند. با `NewMoney`، `NewItem` و `RestoreOrder` مدل بازسازی می‌شود. Total محاسبه‌شده با مقدار ذخیره‌شده مقایسه می‌شود. `RestoreOrder` Domain Event جدید تولید نمی‌کند. در `Process` همان Order با `FOR UPDATE` قفل می‌شود و تغییر Domain، ذخیره وضعیت، Domain Event و پیام بعدی در یک تراکنش انجام می‌شود.

| جدول | نقش |
|---|---|
| orders | وضعیت، customer_id، total و idempotency |
| order_items | snapshot نام و قیمت |
| order_events | رخدادهای داخلی ایجاد/تأیید/لغو |
| inbox_messages | شناسه پیام پردازش‌شده |
| outbox_messages | پیام قابل ارسال به سرویس دیگر |

در این پروژه Saga یک جدول جدا ندارد؛ وضعیت فعلی سفارش و flag پرداخت همان state لازم برای orchestrator ساده را نگهداری می‌کنند. در Saga پیچیده‌تر ممکن است state جدا، deadline و compensation tracking داشته باشیم.

## Use Case دریافت و لیست
`Get` و `List` در Application قرار دارند. Repository `customer_id` را در WHERE لحاظ می‌کند. سفارش مشتری دیگر 404 می‌دهد و وجود آن را فاش نمی‌کند. لیست حداکثر ۵۰ سفارش اخیر است؛ pagination برای سادگی اضافه نشده. Endpoint لغو دستی نیز نداریم؛ مسیر لغو فقط از رد موجودی یا شکست پرداخت آغاز می‌شود.

## تست کد بدون زیرساخت
`domain/order_test.go` انتقال‌های نامعتبر، مبلغ، overflow و کپی Items را بررسی می‌کند. `application/service_test.go` با Fake Catalog و Repository، ثبت سفارش، درخواست تکراری و مسیر Saga را تست می‌کند. در اجرای این تست‌ها RabbitMQ یا PostgreSQL وجود ندارد؛ تست اتمیک بودن واقعی SQL و delivery در `scripts/smoke.py` و تست‌های integration آینده بررسی می‌شود.

فصل بعد: [[10-Payment Service]].

---
بازگشت به [[00-شروع و فهرست]]
