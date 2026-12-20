# 14 — Docker Compose، Makefile و مالکیت داده

## یک Dockerfile مشترک، شش Binary
Dockerfile چندمرحله‌ای Go با `prepared` شروع می‌شود: Go 1.23 Alpine، protoc، pluginهای Go/Go-gRPC و dependencyها. `protoc` قرارداد Catalog را تولید می‌کند و `go mod tidy` وابستگی‌ها و go.sum را آماده می‌کند. مرحله `test` تست و vet را اجرا می‌کند. مرحله `build` از ARG TARGET استفاده می‌کند؛ مثلاً `services/order`. Binary با CGO غیرفعال تولید می‌شود و در runtime Alpine با کاربر non-root اجرا می‌شود. Gateway هم از همین Dockerfile با TARGET=gateway استفاده می‌کند.

پنج microservice و Gateway شش تصویر/فرایند جدا دارند. Docker Compose برای هر سرویس ENV و depends_on خودش را مشخص می‌کند. React Dockerfile جدا دارد: Node 22 و Vite برای build، Nginx برای runtime. پکیج‌های اصلی نسخه مشخص دارند؛ go.sum و package-lock به دلیل عدم دسترسی شبکه در ساخت بسته تولید نشده‌اند و first build آن‌ها را حل می‌کند. برای reproducibility واقعی باید پس از build موفق lockfileها و image digestها ثبت شوند.

## Compose و شبکه
Compose به صورت پیش‌فرض شبکه داخلی می‌سازد. DNS داخلی نام سرویس‌ها را به کانتینر تبدیل می‌کند. `localhost` داخل Order به خود Order اشاره دارد، نه میزبان یا Catalog. به همین دلیل آدرس gRPC برابر `catalog:9090` است. دیتابیس و AMQP فقط داخلی هستند. Gateway و UI و Management پورت host محدود به localhost دارند.

```mermaid
flowchart TD
    H[Host localhost] -->|3000| F[frontend]
    H -->|8080| G[gateway]
    H -->|15672| R[rabbitmq]
    subgraph NET[Compose private network]
      F --> G
      G --> S[Five Go services]
      S --> D[(PostgreSQL)]
      S --> R
    end
```

`depends_on` همراه healthcheck ترتیب اولیه بالا آمدن را تنظیم می‌کند. تضمین نمی‌کند سرویس بعداً قطع نشود. `platform/postgres.Open` تا ۳۰ تلاش اتصال دارد و broker worker در قطع اتصال reconnect می‌کند. HTTP server با SIGTERM shutdown محدود دارد. توقف کامل workerها قبل از DB close در این دمو ساده‌سازی شده و production باید shutdown orchestration دقیق‌تری داشته باشد.

## پنج دیتابیس روی یک PostgreSQL

| DB | Role | جداول اصلی |
|---|---|---|
| identity_db | identity_app | users |
| catalog_db | catalog_app | products |
| order_db | order_app | orders, order_items, order_events, inbox/outbox |
| inventory_db | inventory_app | stock_items, reservations, reservation_items, inbox/outbox |
| payment_db | payment_app | payments, inbox/outbox |

`deployments/postgres/init.sql` فقط هنگام ساخت volume خالی اجرا می‌شود. هر role مالک DB خودش است و CONNECT عمومی روی پنج DB لغو شده است. در محیط آموزشی مدیریت با role postgres ممکن است؛ سرویس‌ها از DSNهای جدا استفاده می‌کنند.

**Database per Service** به معنی مالکیت داده و جلوگیری از دسترسی مستقیم سایر سرویس‌هاست، نه الزاماً سخت‌افزار مستقل. PostgreSQL مشترک failure domain و منابع مشترک دارد. production می‌تواند DBهای سرویس‌ها را جداگانه مستقر کند.

## Migration و SQL مستقیم
هر سرویس `adapters/postgres/schema.sql` را با `go:embed` در binary دارد و در startup با `Migrate` اجرا می‌کند. فایل‌ها `CREATE TABLE IF NOT EXISTS` و seed idempotent دارند. سرویس‌های async schema Inbox/Outbox را نیز می‌گیرند. این روش migration versioned نیست؛ اگر schema تغییر کند لازم است migration صریح نوشته شود. برای آموزش از sqlc و Goose صرف نظر کرده‌ایم تا SQL، scan و transaction بدون generated code دیده شوند. بعداً می‌توان Repository را با sqlc و migrationها را با Goose جایگزین کرد؛ Domain و Use Case عمدتاً بدون تغییر می‌مانند.

## مشاهده مستقیم DB برای ارائه

```bash
docker compose exec -T postgres psql -U postgres -d order_db -c 'SELECT id,status,total,payment_ready FROM orders ORDER BY created_at DESC LIMIT 10;'
docker compose exec -T postgres psql -U postgres -d order_db -c 'SELECT order_id,kind,occurred_at FROM order_events ORDER BY occurred_at;'
docker compose exec -T postgres psql -U postgres -d inventory_db -c 'SELECT * FROM stock_items;'
docker compose exec -T postgres psql -U postgres -d payment_db -c 'SELECT order_id,status,amount FROM payments;'
docker compose exec -T postgres psql -U postgres -d order_db -c 'SELECT id,destination,published_at FROM outbox_messages ORDER BY created_at;'
```

این دستورات فقط برای مشاهده demo توسط مدیر هستند؛ هیچ سرویس کاربردی به DB سرویس دیگر متصل نمی‌شود.

## Volume و محیط اجرا
`pgdata` برای PostgreSQL و `rabbitdata` برای RabbitMQ. `make down` داده‌ها را حفظ می‌کند. `make reset` volumeهای همین پروژه را حذف می‌کند. تغییر init SQL روی volume موجود خودکار اعمال نمی‌شود. Secret و رمزهای ثابت در Compose برای آموزش هستند؛ از اجرای اینترنتی این تنظیمات خودداری کنید.

فصل بعد: [[15-تست و سناریوی ارائه]].

---
بازگشت به [[00-شروع و فهرست]]
