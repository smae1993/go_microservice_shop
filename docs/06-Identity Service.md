# 06 — Identity Service

## مرز مسئولیت
ثبت‌نام، ورود، تولید هویت کاربر، هش رمز عبور و صدور JWT. این سرویس مالک User است؛ Order فقط CustomerID دارد. پروفایل کامل، RBAC، Refresh Token و Session server-side در دمو وجود ندارند. JWT به مدت دو ساعت اعتبار دارد.

```text
services/identity/
├── cmd/server/main.go
└── internal/
    ├── domain/user.go
    ├── application/service.go
    └── adapters/
        ├── http/handler.go
        ├── postgres/repository.go
        ├── postgres/schema.sql
        └── security/security.go
```

## Tactical DDD
User یک Aggregate Root با ID، Email، Hash و Active است. Email یک Value Object است که فضای اضافی حذف و حروف کوچک می‌شود و شکل ایمیل کنترل می‌شود. `NewUser` داده ضروری را بررسی می‌کند؛ `CanLogin` کاربر غیرفعال را رد می‌کند. `Suspend` رفتار دامنه است ولی API مدیریت کاربر را پیاده نکرده‌ایم.

یکتایی ایمیل نیازمند بررسی بین چند User است و فقط با متد Entity حل نمی‌شود. جدول `users` قید UNIQUE دارد؛ Repository خطای SQL `23505` را به Conflict تبدیل می‌کند. این قانون با درخواست‌های همزمان هم برقرار است.

## Clean Architecture

| فایل | وظیفه |
|---|---|
| `domain/user.go` | Email VO، User، CanLogin، Suspend |
| `application/service.go` | Register/Login، UserRepository، PasswordHasher، TokenIssuer |
| `adapters/security/security.go` | bcrypt و فراخوانی `platform/auth` |
| `adapters/postgres/repository.go` | INSERT و SELECT، بازسازی User |
| `adapters/http/handler.go` | خواندن JSON، پاسخ HTTP |
| `cmd/server/main.go` | ساخت Service و تزریق concrete adapter |

## جریان ثبت‌نام

```mermaid
sequenceDiagram
    participant B as Browser
    participant G as Gateway
    participant H as Identity HTTP
    participant A as Application
    participant D as Domain
    participant DB as Identity DB
    B->>G: POST /api/auth/register
    G->>H: proxy request
    H->>A: Register(credentials)
    A->>D: NewEmail
    A->>A: PasswordHasher.Hash (bcrypt adapter)
    A->>D: NewUser
    A->>DB: Repository.Create
    A-->>H: user_id, email, JWT
    H-->>B: 201
```

`PasswordHasher` یک Port است. Domain رمز خام را هش نمی‌کند و HTTP Handler هم مسئول الگوریتم رمز نیست. bcrypt خروجی hash همراه salt را در `password_hash` ذخیره می‌کند. رمز ۸ تا ۷۲ بایت در ثبت‌نام پذیرفته می‌شود؛ محدودیت ۷۲ بایت با bcrypt هماهنگ است.

## JWT و احراز هویت درخواست بعدی
`platform/auth/token.go` JWT HS256 ساده با `sub`، `exp` و `iss` تولید و تأیید می‌کند. Gateway با همان secret امضا، issuer، expiration و subject را بررسی می‌کند. هویت معتبر به `X-User-ID` در شبکه داخلی تبدیل می‌شود. هدر ورودی کاربر حذف می‌شود تا از جعل ساده جلوگیری شود. سرویس‌های Order و Payment فقط سفارش‌های همان شناسه را برمی‌گردانند.

```bash
curl -s http://localhost:8080/api/auth/register   -H 'Content-Type: application/json'   -d '{"email":"learner@example.com","password":"password123"}'
```

اگر ایمیل قبلاً ثبت شده، login را امتحان کنید. در این دمو secret پیش‌فرض و TLS غیرفعال فقط برای localhost هستند. در production از کتابخانه JWT بررسی‌شده، کلیدهای مدیریت‌شده، rate limit، MFA یا IdP، سیاست لغو توکن و امنیت شبکه استفاده شود.

فصل بعد: [[07-Catalog Service]].

---
بازگشت به [[00-شروع و فهرست]]
