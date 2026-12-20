# 04 — Clean Architecture در Go

## چهار مسئولیت و Composition Root

```mermaid
flowchart TD
    M[main.go Composition Root] --> H[HTTP / gRPC / Consumer adapters]
    M --> P[PostgreSQL / gRPC Client adapters]
    H --> A[Application Use Cases / Ports]
    P --> A
    P --> D[Domain Model]
    A --> D
```

فلش‌ها جهت وابستگی سورس‌کد هستند. Repository هنگام اجرا توسط Application صدا زده می‌شود، اما نوع concrete آن در Application import نشده است. این دو جهت را با هم اشتباه نگیرید.

| لایه | مسئولیت | مثال در سورس |
|---|---|---|
| Domain | قوانین خالص و مدل دامنه | `internal/domain/order.go` |
| Application | Use Case، هماهنگی، Port | `internal/application/place_order.go` |
| Inbound Adapter | دریافت و ترجمه درخواست | `internal/adapters/http/handler.go` |
| Outbound Adapter | پیاده‌سازی Port بیرونی | `internal/adapters/postgres/repository.go` |
| Infrastructure | اتصال DB، AMQP، HTTP، config | `platform/postgres` و `platform/broker` |
| Composition Root | ساخت concrete و تزریق | `cmd/server/main.go` |

در این پروژه `inbound` و `outbound` را به عنوان زیرپوشه اضافی نساخته‌ایم؛ نقش Adapter از فایل و قرارداد آن مشخص است. `platform` زیرساخت فنی مشترک است. Clean Architecture فرمول نام پوشه نیست؛ معیار اصلی Dependency Rule است.

## مثال جهت اجرا در ثبت سفارش

```mermaid
sequenceDiagram
    participant H as HTTP Handler
    participant U as Place Use Case
    participant C as CatalogReader port
    participant D as Order Domain
    participant R as Repository port
    H->>U: Place(customer,key,input)
    U->>C: GetProduct(id)
    C-->>U: ProductSnapshot
    U->>D: NewItem, NewOrder
    D-->>U: valid aggregate
    U->>R: Create(order, command)
    R-->>U: persisted order
    U-->>H: View DTO
```

Use Case یک سناریوی هدف‌دار است، مانند PlaceOrder، Login یا CommitStock؛ لزوماً یک struct جدا برای هر Use Case لازم نیست. ما برای کاهش فایل‌ها در Identity/Catalog/Inventory/Payment از `application.Service` استفاده می‌کنیم. در Order چون مسیر Place و Saga مهم است، آن‌ها را در فایل‌های جدا نوشته‌ایم.

## Port و Adapter
در `services/order/internal/application/ports.go` قرارداد `CatalogReader` وجود دارد:

```go
type CatalogReader interface {
    GetProduct(context.Context, string) (ProductSnapshot, error)
}
```

Application نمی‌داند این قرارداد gRPC است یا Fake. در `adapters/catalog/client.go` پیاده‌سازی واقعی و در `application/service_test.go` یک Fake داریم. بنابراین Use Case را بدون شبکه تست می‌کنیم.

## Dependency Inversion و Injection
در `services/order/cmd/server/main.go` ابتدا DB و اتصال gRPC ساخته می‌شود، سپس Repository و Catalog Client، سپس Service، در نهایت HTTP Handler و Consumer. constructor، وابستگی‌ها را دریافت می‌کند.

```go
s := application.New(
    repo.Repository{DB: db},
    catalog.Client{RPC: pb.NewCatalogServiceClient(conn)},
    id.New,
)
```

Dependency Injection یعنی شیء مورد نیاز از بیرون داده شود؛ Dependency Inversion یعنی لایه سطح بالا به abstraction وابسته باشد، نه concrete بیرونی. این دو مرتبط ولی یکسان نیستند. DI Container لازم نداریم.

## DTO در برابر Domain در برابر Database Model
JSON ورودی PlaceOrder شامل product_id و quantity است. این DTO با domain.Item فرق دارد که نام و قیمت معتبر و رفتار محاسبه Subtotal دارد. دیتابیس هم شکل جدول `order_items` دارد. Repository بین این سه مدل (به ویژه Domain و SQL) تبدیل انجام می‌دهد. `RestoreOrder` برای بازسازی سفارش موجود است؛ Factory `NewOrder` برای ایجاد سفارش تازه و Domain Event آن است.

## Clean و Hexagonal و DDD
Clean روی جهت وابستگی و جدا کردن Use Caseها از جزئیات تأکید می‌کند. Hexagonal روی Portها و Adapterهای اطراف هسته تأکید می‌کند. در این پروژه می‌توان هر دو تعبیر را دید. Tactical DDD تعیین می‌کند داخل Domain چه اجزایی بسازیم. این سه رقیب یکدیگر نیستند. یک CRUD ساده می‌تواند به صورت Layered بدون Rich Domain پیچیده هم نوشته شود.

فصل بعد: [[05-Tactical DDD]].

---
بازگشت به [[00-شروع و فهرست]]
