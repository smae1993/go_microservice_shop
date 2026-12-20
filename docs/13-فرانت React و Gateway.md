# 13 — فرانت React و API Gateway

## ساختار فرانت

```text
frontend/
├── src/
│   ├── main.jsx       # App، state، فرم، کاتالوگ، سفارش و پرداخت
│   ├── api.js         # wrapper fetch و headerها
│   └── style.css      # RTL ساده و responsive
├── index.html
├── vite.config.js
├── package.json
├── Dockerfile
└── nginx.conf
```

عمداً Next.js، Router، Redux، Tailwind و component library اضافه نکردیم تا رفتار شبکه و معماری backend مرکز توجه باشد. React SPA ساده با useState و useEffect کافی است. UI فارسی و راست‌چین است.

## stateهای مهم
- `session`: JWT و شناسه/ایمیل کاربر در sessionStorage. logout آن را پاک می‌کند. این ذخیره‌سازی برای دمو است، نه الگوی امن نهایی برای اپ عمومی.
- `products`, `stock`: دو API مستقل Catalog و Inventory.
- `cart`: انتخاب موقت client، نه سبد خرید سروری.
- `orders`, `selected`: لیست سفارش کاربر و جزئیات انتخاب‌شده.
- `keyRef`: Idempotency-Key برای تلاش ثبت همان سفارش؛ هنگام تغییر سبد یا ثبت موفق پاک می‌شود.
- `busy`, `error`, `notice`: وضعیت UI.

`refreshPublic` با Promise.all کاتالوگ و موجودی را می‌خواند. `refreshOrders` وضعیت سفارش‌ها را می‌گیرد. useEffect هر ۱۸۰۰ms polling می‌کند و با AbortController هنگام unmount درخواست‌ها را لغو می‌کند. Polling به جای WebSocket انتخاب شد تا سیستم ساده بماند. برخی stateهای بسیار سریع ممکن است در UI دیده نشوند. UI قیمت تقریبی نشان می‌دهد؛ سرور قیمت معتبر را حساب می‌کند. `api.js` Authorization و Idempotency-Key را می‌فرستد و خطاهای JSON را تبدیل می‌کند.

## Gateway کدخوانی
`gateway/cmd/server/main.go` فقط با کتابخانه استاندارد Go (`httputil.ReverseProxy`) نوشته شده است. Route دارای prefix، private و proxy است. مسیر باید دقیقاً prefix یا prefix + `/` باشد تا `/api/orders-other` اشتباهاً match نشود. JWT مسیرهای Order و Payment بررسی می‌شود. `X-User-ID` ورودی حذف و پس از اعتبارسنجی از Claim `sub` ساخته می‌شود.

```mermaid
sequenceDiagram
    participant R as React
    participant N as Nginx
    participant G as Go Gateway
    participant O as Order HTTP
    R->>N: POST /api/orders + Bearer + Idempotency-Key
    N->>G: same path
    G->>G: verify JWT and strip spoofed headers
    G->>O: X-User-ID + request
    O-->>G: 202 + Order DTO
    G-->>R: response through Nginx
```

## REST API Reference

| Method | Path | JWT | پاسخ موفق |
|---|---|---|---|
| GET | /health | خیر | 200 |
| POST | /api/auth/register | خیر | 201 + token |
| POST | /api/auth/login | خیر | 200 + token |
| GET | /api/products | خیر | 200 + array |
| GET | /api/products/{id} | خیر | 200 + product |
| GET | /api/stock | خیر | 200 + array |
| POST | /api/orders | بله + Idempotency-Key | 202 + order |
| GET | /api/orders | بله | 200 + orders |
| GET | /api/orders/{id} | بله | 200 + order |
| GET | /api/payments/{orderID} | بله | 200 + payment |
| POST | /api/payments/{orderID}/simulate | بله | 200 + payment |

HTTP 400 ورودی نامعتبر، 401 احراز هویت، 404 منبع وجود ندارد/متعلق به کاربر نیست، 409 تعارض و 500 خطای داخلی است. اگر Gateway به سرویس نرسد 502 می‌دهد.

## نمونه curl مستقل از React

```bash
# ابتدا از پاسخ login/register مقدار token را کپی کنید
TOKEN='paste-your-jwt-here'
curl -s http://localhost:8080/api/orders   -H "Authorization: Bearer $TOKEN"   -H 'Idempotency-Key: demo-order-001'   -H 'Content-Type: application/json'   -d '{"items":[{"product_id":"mouse","quantity":1}]}'
# ID سفارش را کپی کنید
ORDER='paste-order-id'
curl -s "http://localhost:8080/api/orders/$ORDER"   -H "Authorization: Bearer $TOKEN"
# پس از payment_ready=true
curl -s "http://localhost:8080/api/payments/$ORDER/simulate"   -H "Authorization: Bearer $TOKEN"   -H 'Content-Type: application/json'   -d '{"outcome":"success"}'
```

## اجرای توسعه فرانت بدون Build کامل
در صورت نصب Node 22 و دسترسی اینترنت:

```bash
cd frontend
npm install
npm run dev
```

Vite `/api` را به Gateway روی localhost:8080 proxy می‌کند. باید backend از قبل بالا باشد. در Docker، Nginx هم فایل‌های static را سرو و `/api/` را proxy می‌کند؛ چون مرورگر همان origin را می‌بیند نیازی به CORS پیچیده نداریم.

فصل بعد: [[14-Docker و دیتابیس]].

---
بازگشت به [[00-شروع و فهرست]]
