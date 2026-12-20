# Shop DDD — فروشگاه آموزشی میکروسرویس با Go

یک پروژه کوچک برای یادگیری و ارائه عملی Strategic DDD، Tactical DDD، Clean Architecture، gRPC، RabbitMQ و Saga. پنج سرویس مستقل، یک Gateway، فرانت React و پنج دیتابیس منطقی PostgreSQL در یک سرور.

## اجرا

پیش‌نیاز: Docker Engine یا Docker Desktop با Compose v2 جدید (پشتیبانی از `--wait`)، Make و اتصال اینترنت هنگام اولین Build. پورت‌های 3000، 8080، 15672 روی localhost آزاد باشند. برای Smoke Test به Python 3 نیاز است. برای اجرای Unit Test بدون Docker به Go 1.23+ نیاز است.

```bash
make up
```

- فروشگاه: http://localhost:3000
- Gateway API: http://localhost:8080
- RabbitMQ Management: http://localhost:15672 — `shop` / `shop_demo`

از فرانت ثبت‌نام کنید، محصول انتخاب کنید، سفارش ثبت کنید. وضعیت سفارش به‌صورت خودکار به‌روز می‌شود. پرداخت آزمایشی موفق و ناموفق را امتحان کنید. مبلغ‌ها در backend به ریال و در frontend به تومان هستند.

```bash
make ps             # وضعیت 9 کانتینر
make logs S=order   # لاگ یک سرویس
make smoke          # تست Black-box روی سیستم روشن؛ یک کالا مصرف می‌کند
make test-unit      # تست هسته بدون دیتابیس/شبکه
make test           # build مرحله تست Go در Docker
make generate       # تولید فایل‌های protobuf و go.sum روی میزبان (اختیاری)
make down           # توقف؛ داده‌ها باقی می‌مانند
make reset          # حذف کامل داده‌های آزمایشی و صف‌ها
```

## مستندات فارسی Obsidian

در Obsidian گزینه **Open folder as vault** را بزنید و پوشه `docs/` را باز کنید. از [00-شروع و فهرست](docs/00-شروع%20و%20فهرست.md) شروع کنید. فصل‌ها با Wiki Link و نمودارهای Mermaid به هم متصل‌اند و افزونه ثالث لازم نیست. برای خواندن بدون Obsidian، فایل‌های Markdown هم کافی‌اند.

## ساختار

```text
shop-ddd/
├── services/{identity,catalog,inventory,order,payment}/
│   ├── cmd/server/main.go
│   └── internal/{domain,application,adapters}/
├── gateway/cmd/server/main.go
├── contracts/{proto,events}/
├── platform/{auth,broker,fault,httpx,id,postgres}/
├── frontend/
├── deployments/postgres/init.sql
├── docs/
├── scripts/smoke.py
├── Dockerfile
├── compose.yaml
├── go.mod
└── Makefile
```

مسیر `contracts/catalogpb/` در مرحله Docker Build تولید می‌شود؛ با `make generate` می‌توان آن و `go.sum` را برای مطالعه و کار محلی استخراج کرد. `go.mod` مشترک فقط برای کاهش پیچیدگی ابزار توسعه است؛ هر سرویس Binary، فرایند، کانتینر و دیتابیس مستقل دارد.

## محدوده و وضعیت اعتبارسنجی

این پروژه **آموزشی و محلی** است؛ پرداخت واقعی، سبد خرید سروری، پنل مدیریت، ارسال، تخفیف، تمدید نشست، refund و expiration رزرو را ندارد. دیتابیس‌ها با `database/sql` و SQL خوانا (بدون sqlc/Goose) ساخته می‌شوند. RabbitMQ تک‌نودی، TLS غیرفعال و JWT با secret آزمایشی است. مقادیر پیش‌فرض Compose برای production مناسب نیستند.

۲۰ مورد Unit Test پاس شده‌اند؛ هسته Domain/Application، Adapterهای HTTP مستقل، Gateway، فایل proto، YAML و بررسی نحوی JSX نیز در محیط ساخت این بسته بررسی شده‌اند. Docker و دسترسی شبکه برای دانلود dependencyها در محیط ساخت موجود نبوده؛ بنابراین Build کانتینرها، اجرای واقعی PostgreSQL/RabbitMQ/gRPC و Smoke Test هنوز در این محیط اجرا نشده‌اند. جزئیات در [گزارش اعتبارسنجی](docs/16-اعتبارسنجی%20و%20محدودیت‌ها.md) موجود است.
