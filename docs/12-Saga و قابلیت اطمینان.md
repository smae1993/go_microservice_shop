# 12 — Saga، Outbox، Inbox و سازگاری نهایی

## مسئله تراکنش توزیع‌شده
در یک مونولیت می‌توان تغییر سه جدول را در یک transaction گذاشت. اینجا Order، Inventory و Payment دیتابیس‌های مستقل دارند و پرداخت واقعی نیز تراکنش خارجی است. SQL transaction عادی نمی‌تواند هر سه را atomically تغییر دهد. Saga با چند تراکنش محلی و عملیات جبرانی، فرایند را هماهنگ می‌کند.

## Orchestration و Choreography
در Choreography هر سرویس با مشاهده Event تصمیم به مرحله بعد می‌گیرد. در Orchestration یک هماهنگ‌کننده مراحل را مدیریت می‌کند. ما Order Application را orchestrator کرده‌ایم تا برای یادگیری تمام جدول تصمیم‌ها در `services/order/internal/application/checkout_saga.go` مشخص باشد. Orchestrator فقط دستور می‌دهد؛ قانون رزرو و پرداخت را سرویس‌های مالک اعمال می‌کنند.

```mermaid
sequenceDiagram
    participant U as Client
    participant O as Order
    participant C as Catalog
    participant I as Inventory
    participant P as Payment
    U->>O: POST orders
    O->>C: gRPC GetProduct
    C-->>O: authoritative snapshot
    O->>O: Save order + outbox
    O-->>U: 202 Accepted
    O-)I: ReserveStock
    I->>I: Local stock transaction
    I--)O: StockReserved
    O-)P: CreatePayment
    P--)O: PaymentReady
    U->>P: Simulate success
    P--)O: PaymentSucceeded
    O-)I: CommitStock
    I--)O: StockCommitted
    O->>O: Confirm order
    U->>O: GET order
    O-->>U: confirmed
```

فلش‌های ناهمزمان از طریق RabbitMQ و Outbox/Inbox هستند؛ Gateway برای خوانایی حذف شده است.

## جدول رفتار Orchestrator

| رویداد ورودی | متد Domain | وضعیت | پیام بعدی |
|---|---|---|---|
| Place | NewOrder | pending_stock | Reserve |
| Reserved | MarkStockReserved | awaiting_payment | CreatePayment |
| Rejected | RejectStock | cancelled | ندارد |
| PaymentReady | MarkPaymentReady | awaiting_payment | ندارد |
| PaymentSucceeded | MarkPaid | committing_stock | Commit |
| PaymentFailed | StartCancellation | cancelling | Release |
| Committed | Confirm | confirmed | ندارد |
| Released | FinishCancellation | cancelled | ندارد |

OrderConfirmed و OrderCancelled رخدادهای محلی ذخیره می‌شوند. Saga به طور مستقیم DB دیگر را تغییر نمی‌دهد.

## مسیر شکست پرداخت (Compensation)

```mermaid
sequenceDiagram
    participant U as Client
    participant P as Payment
    participant O as Order
    participant I as Inventory
    U->>P: Simulate failure
    P--)O: PaymentFailed
    O->>O: StartCancellation
    O-)I: ReleaseStock
    I->>I: release reservation
    I--)O: StockReleased
    O->>O: FinishCancellation
```

Compensation به معنی rollback تراکنش قبلی در دیتابیس دیگر نیست. Release یک عملیات تجاری جدید است که اثر رزرو را جبران می‌کند. اگر Payment موفق ولی Inventory موقتاً قطع باشد، سفارش در committing_stock می‌ماند؛ پیام Commit بعداً پردازش می‌شود. اگر شکست دائمی باشد، این دمو به صورت خودکار refund نمی‌کند و نیاز به رسیدگی دارد. در محصول واقعی باید refund saga و reconciliation تعریف شود.

## Transactional Outbox
نمونه غلط:

```text
INSERT order; COMMIT;
// crash here
publish RabbitMQ;
```

Order ذخیره شده ولی Inventory خبر ندارد. راه حل: داده و پیام در یک DB transaction ذخیره شوند.

```mermaid
flowchart TD
    A[Application command] --> T[Local transaction]
    T --> D[(Business tables)]
    T --> O[(Outbox messages)]
    O --> R[Relay worker]
    R -->|persistent + confirm| B[RabbitMQ]
    B --> C[Consumer]
```

در `platform/postgres/postgres.go` متد `Enqueue` Envelope را JSON می‌کند و در outbox ذخیره می‌کند. `RelayOne` رکورد منتشرنشده را با `FOR UPDATE SKIP LOCKED` انتخاب می‌کند. Relay با Publisher Confirm ارسال می‌کند و سپس published_at را ثبت می‌کند. اگر publish شکست بخورد transaction rollback می‌شود. Worker هنگام نبود پیام هر ۲۵۰ میلی‌ثانیه صبر می‌کند. در دمو تراکنش هنگام publish کوتاه و با یک پیام نگه داشته می‌شود؛ در throughput بالا بهتر است claim/lease یا CDC طراحی شود.

## Inbox و Idempotency
Consumer پیام را دریافت می‌کند، `Seen` سعی می‌کند ID را در inbox وارد کند. اگر قبلاً وجود دارد، transaction بدون اجرای مجدد عملیات commit می‌شود. اگر جدید است، تغییر state و Outbox پیام بعدی در همان تراکنش انجام می‌شوند. Ack بعد از commit است. Crash پیش از commit باعث rollback و re-delivery می‌شود؛ Crash پس از commit و پیش از Ack باعث پیام تکراری می‌شود که Inbox آن را می‌گیرد.

سه سطح مستقل کنترل تکرار داریم: `Idempotency-Key` برای POST سفارش، Inbox برای Message ID و قید unique/order_id برای تکرار منطقی reservation/payment. هیچ کدام به تنهایی کافی نیستند. تفاوت HTTP 202 و تأیید سفارش را همیشه حفظ کنید.

## سازگاری نهایی و سناریوهای خرابی

| خرابی | نتیجه این دمو | رفتار مورد انتظار |
|---|---|---|
| Catalog پیش از ثبت قطع | Place خطا می‌دهد | retry با همان key |
| RabbitMQ بعد از ثبت قطع | outbox ذخیره | relay reconnect و publish |
| Inventory متوقف | pending_stock یا committing_stock | پیام در صف باقی می‌ماند |
| Payment متوقف | awaiting_payment | پس از بازگشت پرداخت ایجاد می‌شود |
| پردازش تکراری | Inbox یا وضعیت نهایی | بدون رزرو/پرداخت مجدد |
| پیام خراب یا انتقال نامعتبر | dead queue | مشاهده و تحلیل دستی |
| پرداخت ناموفق | release و cancelled | موجودی واقعی ثابت |

این مدل تضمین نمی‌کند هر خرید در زمان محدود پایان یابد. TTL رزرو، timeout workflow، پیام‌های بسیار دیررس، اصلاح دستی پرداخت و monitoring production هنوز پیاده نشده‌اند. «Eventually consistent» به معنی تضمین خودکار تکمیل در هر خرابی نیست؛ به retry و امکان بازیابی وابسته است.

فصل بعد: [[13-فرانت React و Gateway]].

---
بازگشت به [[00-شروع و فهرست]]
