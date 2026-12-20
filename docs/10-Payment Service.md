# 10 — Payment Service: پرداخت آزمایشی

## مرز و Tactical DDD
Payment با ID مستقل و OrderID مرتبط است. CustomerID برای کنترل مالکیت، Amount برای مبلغ مورد انتظار، Status و Reference برای نتیجه تراکنش نگهداری می‌شوند. در این دمو هر سفارش تنها یک پرداخت و یک نتیجه نهایی دارد.

```mermaid
stateDiagram-v2
    [*] --> pending: CreatePayment
    pending --> succeeded: verified success
    pending --> failed: verified failure
    succeeded --> [*]
    failed --> [*]
```

`NewPayment` شناسه‌ها و مبلغ غیرمنفی را بررسی می‌کند. `Succeed(verifiedAmount,reference)` فقط از Pending به Succeeded می‌رود و مبلغ و Reference را کنترل می‌کند. `Fail()` فقط از Pending مجاز است. پرداخت نهایی تغییر نتیجه نمی‌دهد. این قواعد در `domain/payment.go` قرار دارند نه در HTTP Handler.

## مسیر کد

```text
services/payment/internal/
├── domain/payment.go
├── application/service.go
└── adapters/
    ├── gateway/demo.go
    ├── http/handler.go
    └── postgres/{repository.go,schema.sql}
```

Port `DemoGateway.Verify` نتیجه ساختگی اما کنترل‌شده را می‌دهد. Adapter `gateway.Demo` مبلغ را از Payment موجود می‌گیرد، نه از JSON کاربر. **پرداخت آزمایشی است و هیچ کارت بانکی، پول واقعی یا callback بانکی وجود ندارد.** Endpoint Simulate فقط وقتی `DEMO_PAYMENT=true` باشد ثبت می‌شود. مقدار در Compose به‌صورت آگاهانه true است.

## Use Case ایجاد پرداخت
پس از StockReserved، Order دستور `payment.create.v1` با OrderID، CustomerID و Amount را می‌فرستد. `Service.Handle` در تراکنش محلی Payment را پیدا می‌کند؛ اگر موجود و مبلغ/مالک یکسان باشد تکرار بی‌خطر است. اگر موجود نیست Factory آن را ایجاد می‌کند و `payment.ready.v1` در Outbox ذخیره می‌شود. Order با دریافت این پیام flag `payment_ready` را فعال می‌کند.

## Use Case Simulate

```mermaid
sequenceDiagram
    participant B as Browser
    participant P as Payment HTTP / Application
    participant D as Payment domain
    participant DB as Payment DB
    participant O as Order queue
    B->>P: POST /api/payments/id/simulate
    P->>DB: lock and load payment
    P->>P: validate owner and outcome
    P->>D: Succeed or Fail
    P->>DB: save payment + outbox
    P-->>B: 200
    DB-->>O: Outbox publishes result
```

درخواست کاربر فقط `outcome` است. Service بررسی می‌کند مالک سفارش باشد. سپس Fake Gateway نتیجه را تولید می‌کند و Domain انتقال وضعیت را کنترل می‌کند. Reference با شناسه پرداخت ساخته می‌شود. نتیجه موفق یا ناموفق در همان تراکنش با Outbox ذخیره می‌شود. تکرار نتیجه یکسان 200، تلاش برای تغییر نتیجه نهایی 409 است.

## چرا Order را مستقیم در Payment تغییر نمی‌دهیم؟
Payment مالک Order نیست. در عوض PaymentSucceeded یا PaymentFailed منتشر می‌کند و Order خودش تصمیم می‌گیرد. این همان مرز Strategic DDD است.

## تفاوت پرداخت واقعی
در سیستم واقعی callback از کاربر قابل اعتماد نیست؛ درگاه باید مستقل verify شود، شناسه تراکنش خارجی و مبلغ بررسی شوند، تلاش‌های متعدد و وضعیت unknown مدیریت شوند. در timeout نباید فرض کنیم پرداخت شکست خورده. reconciliation، refund، audit مالی و امنیت اطلاعات الزامی‌اند. همچنین نگه داشتن تراکنش DB هنگام فراخوانی شبکه واقعی باید طراحی جدا داشته باشد؛ Fake Gateway اینجا شبکه ندارد و اجرای آن داخل transaction کوتاه است.

فصل بعد: [[11-ارتباط سرویس‌ها و قراردادها]].

---
بازگشت به [[00-شروع و فهرست]]
