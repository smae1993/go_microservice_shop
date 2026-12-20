# 07 — Catalog Service

## مرز مسئولیت و مدل
Catalog مالک Product و قیمت جاری است، نه موجودی و نه وضعیت سفارش. Product Aggregate Root دارای id، name، sku، price و active است. Money یک Value Object با مقدار صحیح غیرمنفی ریالی است. تغییر قیمت، Publish و Deactivate رفتارهای مدل هستند. دمو کاتالوگ را فقط خواندنی ارائه می‌کند؛ عملیات مدیریت محصول در Domain وجود دارد اما Use Case و API مدیریتی نداریم. داده اولیه از SQL می‌آید.

```text
services/catalog/
├── cmd/server/main.go
└── internal/
    ├── domain/product.go
    ├── application/service.go
    └── adapters/
        ├── http/handler.go
        ├── grpc/server.go
        └── postgres/{repository.go,schema.sql}
```

## Value Object Money
`NewMoney(amount)` عدد منفی را رد می‌کند. `Amount()` مقدار را به بیرون می‌دهد. استفاده از `float64` برای مبلغ مالی می‌تواند خطای گردکردن ایجاد کند. در این نمونه همه مبلغ‌ها یک ارز دارند؛ در مدل چندارزی باید Currency نیز جزء Money باشد.

## دو Inbound Adapter، یک Application

```mermaid
flowchart TD
    F[Frontend REST] --> H[HTTP handler]
    O[Order service] --> G[gRPC server adapter]
    H --> A[Catalog Application]
    G --> A
    A --> R[Repository port]
    R --> P[PostgreSQL adapter]
    A --> D[Product domain]
```

`List()` محصولات فعال را برای UI می‌دهد. `Get(id)` محصول و وضعیت Active را برمی‌گرداند. HTTP و gRPC هر دو همین Service را صدا می‌زنند. این یک مزیت جداسازی Application از Transport است؛ برای اضافه کردن gRPC منطق محصول دوباره نوشته نمی‌شود.

## Protobuf Contract
در `contracts/proto/catalog.proto` یک RPC به نام `GetProduct` داریم. درخواست فقط ID و پاسخ ID، Name، UnitPrice و Active دارد. `protoc` در Docker Build کدهای Go را می‌سازد. برای دیدن فایل‌های تولیدشده روی میزبان `make generate` را اجرا کنید. پاسخ gRPC داخل Order به `ProductSnapshot` تبدیل می‌شود؛ مدل Product از Catalog به Order import نمی‌شود.

## قیمت معتبر
فرانت فقط شناسه و تعداد می‌فرستد. Order هنگام Place قیمت واقعی را از Catalog می‌گیرد و نام و قیمت زمان خرید را در OrderItem ذخیره می‌کند. این Snapshot قیمت قبلی را حفظ می‌کند. دمو تضمین قیمت پیشنهادی برای مدت مشخص (Quote expiration) ندارد؛ قیمت معتبر زمان فراخوانی Catalog است.

## SQL و داده‌های اولیه

| ID | SKU | قیمت ریال | قیمت تومان |
|---|---|---:|---:|
| mouse | MOUSE-01 | 5,000,000 | 500,000 |
| keyboard | KEY-01 | 12,000,000 | 1,200,000 |
| headphone | HEAD-01 | 8,500,000 | 850,000 |

`schema.sql` جدول products با `UNIQUE(sku)` و `CHECK(unit_price>=0)` را می‌سازد. `INSERT ... ON CONFLICT DO NOTHING` داده اولیه را ایجاد می‌کند. Repository با `RestoreProduct` از سطر دیتابیس مدل دامنه را بازسازی می‌کند. دسته‌بندی محصول برای ساده بودن حذف شده است.

```bash
curl -s http://localhost:8080/api/products
curl -s http://localhost:8080/api/products/mouse
```

فصل بعد: [[08-Inventory Service]].

---
بازگشت به [[00-شروع و فهرست]]
