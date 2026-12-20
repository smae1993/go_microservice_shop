# 02 — Strategic DDD: از کسب‌وکار تا مرز سرویس

## Domain و Subdomain
Domain یعنی مسئله کلی کسب‌وکار، اینجا فروشگاه اینترنتی. Subdomain یعنی یک بخش از مسئله در فضای کسب‌وکار. برای این فروشگاه، Ordering، Catalog، Inventory، Payment و Identity را جدا می‌کنیم. در یک کسب‌وکار واقعی ممکن است سفارش Core Domain و احراز هویت Generic Subdomain باشد؛ این طبقه‌بندی به مزیت رقابتی کسب‌وکار وابسته است و قانون جهانی نیست.

```mermaid
flowchart TD
    D[Commerce Domain] --> O[Ordering]
    D --> C[Catalog]
    D --> I[Inventory]
    D --> P[Payment]
    D --> A[Identity]
```

## Bounded Context
Subdomain مسئله را تقسیم می‌کند؛ Bounded Context مرز اعتبار یک مدل و زبان نرم‌افزاری را تعیین می‌کند. همیشه نگاشت یک‌به‌یک نیست. در این تمرین برای سادگی هر Subdomain یک Context و هر Context یک Microservice دارد. می‌توانستیم همین Contextها را به صورت پنج ماژول در یک Modular Monolith نگه داریم.

| Context   | زبان مشترک Ubiquitous Language         | منبع حقیقت                |
| --------- | -------------------------------------- | ------------------------- |
| Identity  | User, Email, Login, Token              | هویت کاربران              |
| Catalog   | Product, SKU, UnitPrice, Published     | قیمت جاری و اطلاعات محصول |
| Ordering  | Order, OrderItem, Total, Confirmed     | وضعیت سفارش و قیمت تاریخی |
| Inventory | StockItem, OnHand, Reserved, Available | موجودی و رزرو             |
| Payment   | Payment, Amount, Reference, Succeeded  | نتیجه پرداخت              |

**چرا Product مشترک نداریم؟** در Catalog محصول نام و قیمت دارد، در Inventory شناسه و موجودی دارد، در Ordering یک Snapshot از نام و قیمت زمان خرید است. تغییر قیمت امروز نباید تاریخچه سفارش قبلی را عوض کند. این تفاوت معنایی به جای یک مدل جهانی با مدل‌های مجزا حل می‌شود.

## Context Mapping
Context Map روابط بین مدل‌ها را مشخص می‌کند، نه صرفاً آدرس IP و پروتکل شبکه. در رابطه Catalog→Ordering، Catalog Upstream و Ordering Downstream است. Ordering از قرارداد عمومی Catalog استفاده می‌کند و پاسخ Protobuf را به `ProductSnapshot` خود تبدیل می‌کند. این Adapter یک لایه ترجمه ساده است؛ در سیستم پیچیده‌تر می‌تواند Anti-Corruption Layer کامل باشد.

```mermaid
flowchart LR
    A[Identity] -->|JWT claims| G[Gateway]
    C[Catalog upstream] -->|Published product contract| O[Ordering downstream]
    O -->|Reserve / Commit / Release| I[Inventory]
    I -->|Reservation outcomes| O
    O -->|Create payment| P[Payment]
    P -->|Payment outcomes| O
```

وابستگی‌های فنی: Order از Catalog پاسخ همزمان می‌خواهد؛ Inventory و Payment از طریق قراردادهای پیام با Order همکاری می‌کنند. همگی API یا قرارداد خود را منتشر می‌کنند و هیچ کدام جداول دیگری را نمی‌خوانند. `contracts` فقط قرارداد مرزی است و شامل Entity دامنه مشترک نیست.

## تصمیم معماری پس از Strategic DDD

- پنج سرویس مستقل با Deployment جدا، ولی یک Monorepo و `go.mod` مشترک برای آموزش.
- یک سرور PostgreSQL با پنج دیتابیس و role مستقل، نه پنج کانتینر دیتابیس. استقلال مالکیت دیتا مهم‌تر از تعداد سرور فیزیکی است.
- ارتباط همزمان gRPC برای قیمت و ارتباط ناهمزمان RabbitMQ برای مراحل خرید.
- Order Orchestrator، نه workflow پراکنده بین سرویس‌ها.

**اگر سیستم واقعی بسیار کوچک بود؟** هزینه شبکه، Retry، Broker، Trace و سازگاری نهایی ممکن است بیش از ارزش Microservices باشد. انتخاب معقول می‌تواند Modular Monolith با همان مرزهای منطقی باشد. هدف آموزشی ما دیدن هزینه‌ها و الگوها به شکل عملی است.

فصل بعد: [[03-معماری کلان]].

---
بازگشت به [[00-شروع و فهرست]]
