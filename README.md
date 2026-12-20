# Shop DDD — فروشگاه آموزشی میکروسرویس با Go

یک پروژه کوچک برای یادگیری و ارائه عملی Strategic DDD، Tactical DDD، Clean Architecture، gRPC، RabbitMQ و Saga. پنج سرویس مستقل (هر کدام با پورت و دیتابیس SQLite جدا)، یک Gateway، فرانت React و RabbitMQ.

## پورت‌ها

| سرویس | HTTP | پورت اضافی | دیتابیس پیش‌فرض (محلی / Docker) |
| --- | --- | --- | --- |
| `frontend` | `3220` | — | — |
| `gateway` | `7080` | — | — |
| `identity` | `7081` | — | `./data/identity.db` / `/data/identity.db` |
| `catalog` | `7082` | `7090` (gRPC) | `./data/catalog.db` / `/data/catalog.db` |
| `inventory` | `7083` | — | `./data/inventory.db` / `/data/inventory.db` |
| `order` | `7084` | — | `./data/order.db` / `/data/order.db` |
| `payment` | `7085` | — | `./data/payment.db` / `/data/payment.db` |
| `rabbitmq` | `15672` (UI) | `5672` (AMQP) | — |

## اجرا با Docker

پیش‌نیاز: Docker Engine یا Docker Desktop با Compose v2 جدید (پشتیبانی از `--wait`)، Make و اتصال اینترنت هنگام اولین Build. پورت‌های `3220`، `5672`، `7080` تا `7085`، `7090` و `15672` روی `127.0.0.1` آزاد باشند.

```bash
make up
```

اگر پورتی روی سیستم شما اشغال است، پورت میزبان در `compose.yaml` را با متغیر محیطی عوض کنید (مثلاً `GATEWAY_PORT=17080 PAYMENT_PORT=17085 make up`). متغیرهای پشتیبانی‌شده: `FRONTEND_PORT`، `GATEWAY_PORT`، `IDENTITY_PORT`، `CATALOG_PORT`، `CATALOG_GRPC_PORT`، `INVENTORY_PORT`، `ORDER_PORT`، `PAYMENT_PORT`، `RABBITMQ_AMQP_PORT` و `RABBITMQ_UI_PORT`.

- فروشگاه: http://localhost:3220
- Gateway API: http://localhost:7080
- RabbitMQ Management: http://localhost:15672 — `shop` / `shop_demo`
- سلامت هر سرویس به‌صورت مستقیم: `http://127.0.0.1:7081/health` تا `7085/health`

نکته: سرویس‌های `order` و `payment` احراز هویت JWT را خودشان انجام نمی‌دهند و هدر `X-User-ID` را از Gateway می‌خوانند؛ پس فرانت همچنان از طریق Gateway (`7080`) به سرویس‌ها وصل می‌شود.

## اجرای سرویس‌ها بدون Docker (محلی با `go run`)

ابتدا فقط RabbitMQ را بالا بیاورید:

```bash
make infra
```

سپس هر سرویس را در یک ترمینال جدا اجرا کنید (پیش‌فرض‌ها روی `127.0.0.1` و `./data/<service>.db` تنظیم شده‌اند):

```bash
JWT_SECRET=shop-local-demo-secret-change-me-123456789 go run ./services/identity/cmd/server
go run ./services/catalog/cmd/server
go run ./services/inventory/cmd/server
go run ./services/order/cmd/server
DEMO_PAYMENT=true go run ./services/payment/cmd/server
JWT_SECRET=shop-local-demo-secret-change-me-123456789 go run ./gateway/cmd/server
```

```bash
make ps             # وضعیت 8 کانتینر
make logs S=order   # لاگ یک سرویس
make smoke          # تست Black-box روی سیستم روشن؛ یک کالا مصرف می‌کند
make test-unit      # تست هسته و آداپترهای SQLite بدون شبکه/Docker
make test           # build مرحله تست Go در Docker
make generate       # تولید فایل‌های protobuf و go.sum روی میزبان (اختیاری)
make down           # توقف؛ فایل‌های SQLite و صف‌ها باقی می‌مانند
make reset          # حذف کامل فایل‌های SQLite آزمایشی و صف‌ها
```
