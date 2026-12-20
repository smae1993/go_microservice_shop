# 05 — Tactical DDD و مدل‌سازی قوانین

## ترتیب مدل‌سازی
پس از تعیین Bounded Context، ابتدا زبان و رفتار کسب‌وکار را بنویسید؛ بعد تصمیم بگیرید چه چیزی Entity یا Value Object است و مرز سازگاری کجاست. جدول SQL را ملاک اولیه قرار ندهید. هدف این است که قوانین در یک محل روشن و قابل تست باشند.

| الگو | معیار تشخیص | نمونه واقعی پروژه |
|---|---|---|
| Entity | هویت در طول زمان ثابت است | User، Product، Order، Payment |
| Value Object | هویت مستقل ندارد، مقدار مهم است | Email، Money، Order Item |
| Aggregate | مجموعه دارای Invariant مشترک | Order به همراه Items |
| Aggregate Root | کنترل تغییرات کل مجموعه | Order |
| Factory | ایجاد نمونه معتبر | NewOrder، NewItem، NewPayment |
| Repository | بازیابی/ذخیره مدل | Order Repository port و adapter |
| Domain Event | واقعیت معنادار داخلی | OrderPlaced، OrderConfirmed، OrderCancelled |
| Domain Service | قاعده دامنه که به یک Entity تعلق ندارد | در این دمو لازم نیست؛ مثال فرضی تخصیص چند انبار |
| Application Service | هماهنگی یک Use Case | Place، Handle، Simulate |

## Entity و Value Object
دو سفارش با مبلغ برابر یک سفارش نیستند، چون ID متفاوت دارند. دو Money با مقدار برابر در همین Context معادل‌اند. `domain.Money` فیلد خصوصی دارد و با `NewMoney` ساخته می‌شود؛ مقدار داخلی منفی نمی‌تواند باشد. مبالغ ریالی در `int64` نگهداری می‌شوند. Order و Catalog تعریف Money جدا دارند. در Payment برای ساده‌سازی از `int64` و کنترل مقدار در Factory استفاده شده است؛ لزوماً برای هر فیلد یک type جدید نیاز نیست.

## Aggregate و Invariant

```mermaid
flowchart TD
    O[Order aggregate root] --> S[Status]
    O --> M[Total Money]
    O --> I1[Order Item 1]
    O --> I2[Order Item 2]
    I1 --> P[Product snapshot]
```

Invariant یعنی شرطی که مدل پس از هر عملیات معتبر باید حفظ کند. Order بدون Item معتبر نیست؛ Total از جمع Itemها محاسبه می‌شود؛ Confirm قبل از MarkPaid مجاز نیست. `Items()` یک کپی از slice می‌دهد تا بیرون نتواند لیست داخلی را عوض کند. OrderItem در این مدل Value Object است؛ اگر ارسال یا مرجوعی هر ردیف هویت مستقل بخواهد می‌تواند Entity شود.

Inventory دو Aggregate دارد: StockItem برای یک محصول، Reservation برای یک سفارش. در این دمو برای all-or-nothing رزرو چند محصول، چند Aggregate در یک تراکنش محلی تغییر می‌کنند. این تصمیم آگاهانه است، نه قانون همیشگی DDD. در انبار بسیار پرترافیک باید contention و مرز تراکنش بازبینی شود.

## Rich Domain Model و Anemic Model

```go
// Anemic: تغییر مستقیم فیلد، قانون پراکنده
// order.Status = "confirmed"

// Rich: خود مدل بررسی می‌کند
err := order.Confirm()
```

Rich Model یعنی داده همراه با رفتار و قواعد. در کد پروژه وضعیت private است. Handler حق ندارد وضعیت سفارش را دستی Confirm کند. Application مسئول است نتیجه معتبر Inventory را دریافت کند و متد Confirm را صدا بزند؛ Domain مسئول است انتقال وضعیت را بررسی کند.

## Domain Event واقعی در پروژه
`services/order/internal/domain/events.go` شامل سه رخداد محلی است. `NewOrder` رخداد OrderPlaced، `Confirm` رخداد OrderConfirmed و مسیرهای لغو OrderCancelled را ثبت می‌کنند. `Events()` کپی آن‌ها را بازمی‌گرداند. Repository رخدادها را در `order_events` در همان تراکنش ذخیره می‌کند. هنگام `RestoreOrder` رخدادها پاک می‌شوند تا بارگذاری سفارش باعث رخداد جدید نشود.

Integration Event قرارداد بین سرویس‌هاست: مثلاً `payment.succeeded.v1` در `contracts/events` تعریف شده و با RabbitMQ حمل می‌شود. Domain Event محلی OrderConfirmed در این نمونه به Broker منتشر نمی‌شود، چون مصرف‌کننده‌ای ندارد. افزودن سرویس ارسال یا اعلان می‌تواند نیاز به تبدیل آن به Integration Event ایجاد کند. Domain نباید JSON یا RabbitMQ را بشناسد.

## Repository و Domain Service
در Go قرارداد Repository را کنار Use Case مصرف‌کننده گذاشته‌ایم. قرار دادن آن در Domain نیز در بعضی معماری‌ها ممکن است. مهم این است که Domain به PostgreSQL وابسته نباشد. Domain Service مستقل فقط وقتی لازم است که رفتار تجاری واقعاً متعلق به هیچ Entity/VO نباشد. `checkout_saga.go` Domain Service نیست؛ هماهنگی سرویس‌های خارجی است و در Application می‌ماند.

فصل بعد: [[06-Identity Service]].

---
بازگشت به [[00-شروع و فهرست]]
