import React, { useEffect, useRef, useState } from 'react';
import { createRoot } from 'react-dom/client';
import '@fontsource/vazirmatn/400.css';
import '@fontsource/vazirmatn/500.css';
import '@fontsource/vazirmatn/600.css';
import { api } from './api.js';
import './style.css';

const money = (n) => `${new Intl.NumberFormat('fa-IR').format(n / 10)} تومان`;
const number = (n) => new Intl.NumberFormat('fa-IR').format(n);

const STATUS_LABELS = {
  pending_stock: 'در انتظار رزرو',
  awaiting_payment: 'در انتظار پرداخت',
  committing_stock: 'در حال کسر موجودی',
  confirmed: 'تأیید شده',
  cancelling: 'در حال آزادسازی',
  cancelled: 'لغو شده',
};

const IN_FLIGHT = new Set(['pending_stock', 'committing_stock', 'cancelling']);
const FINISHED = (o) => o && (o.status === 'confirmed' || o.status === 'cancelled');

const SAGA_STEPS = [
  ['pending_stock', 'رزرو موجودی'],
  ['awaiting_payment', 'پرداخت'],
  ['committing_stock', 'کسر قطعی'],
  ['confirmed', 'تأیید سفارش'],
];

const SERVICES = [
  ['Identity', '7081'],
  ['Catalog', '7082'],
  ['Inventory', '7083'],
  ['Order', '7084'],
  ['Payment', '7085'],
];

function Icon({ name, size = 18 }) {
  const props = {
    width: size,
    height: size,
    viewBox: '0 0 24 24',
    fill: 'none',
    stroke: 'currentColor',
    strokeWidth: 1.6,
    strokeLinecap: 'round',
    strokeLinejoin: 'round',
    'aria-hidden': 'true',
  };
  switch (name) {
    case 'mouse':
      return (
        <svg {...props}>
          <rect x="6" y="3" width="12" height="18" rx="6" />
          <path d="M12 7v4" />
        </svg>
      );
    case 'keyboard':
      return (
        <svg {...props}>
          <rect x="2" y="6" width="20" height="12" rx="2" />
          <path d="M6 10h.01M10 10h.01M14 10h.01M18 10h.01M8 14h8" />
        </svg>
      );
    case 'headphone':
      return (
        <svg {...props}>
          <path d="M3 14a9 9 0 0 1 18 0" />
          <rect x="3" y="13" width="4" height="7" rx="1.5" />
          <rect x="17" y="13" width="4" height="7" rx="1.5" />
        </svg>
      );
    case 'arrow-right':
      return (
        <svg {...props}>
          <path d="M5 12h14M13 6l6 6-6 6" />
        </svg>
      );
    case 'check':
      return (
        <svg {...props}>
          <path d="M5 12.5l4.5 4.5L19 7.5" />
        </svg>
      );
    case 'x':
      return (
        <svg {...props}>
          <path d="M18 6L6 18M6 6l12 12" />
        </svg>
      );
    case 'minus':
      return (
        <svg {...props}>
          <path d="M5 12h14" />
        </svg>
      );
    case 'plus':
      return (
        <svg {...props}>
          <path d="M12 5v14M5 12h14" />
        </svg>
      );
    case 'alert':
      return (
        <svg {...props}>
          <circle cx="12" cy="12" r="9" />
          <path d="M12 8v4M12 16h.01" />
        </svg>
      );
    case 'info':
      return (
        <svg {...props}>
          <circle cx="12" cy="12" r="9" />
          <path d="M12 11v5M12 8h.01" />
        </svg>
      );
    case 'logout':
      return (
        <svg {...props}>
          <path d="M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4M10 17l-5-5 5-5M5 12h11" />
        </svg>
      );
    case 'layers':
      return (
        <svg {...props}>
          <path d="M12 3l9 4.5-9 4.5-9-4.5L12 3z" />
          <path d="M3 12l9 4.5 9-4.5" />
          <path d="M3 16.5L12 21l9-4.5" />
        </svg>
      );
    default:
      return (
        <svg {...props}>
          <rect x="4" y="4" width="16" height="16" rx="3" />
        </svg>
      );
  }
}

function readSession() {
  try {
    return JSON.parse(sessionStorage.getItem('shop-session') || 'null');
  } catch {
    return null;
  }
}

function App() {
  const [session, setSession] = useState(readSession);
  const [products, setProducts] = useState([]);
  const [stock, setStock] = useState({});
  const [cart, setCart] = useState({});
  const [orders, setOrders] = useState([]);
  const [selected, setSelected] = useState(null);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [register, setRegister] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [loading, setLoading] = useState(true);
  const keyRef = useRef(null);
  const token = session?.token;

  const refreshPublic = async (signal) => {
    const [ps, ss] = await Promise.all([api('/products', { signal }), api('/stock', { signal })]);
    setProducts(ps);
    setStock(Object.fromEntries(ss.map((s) => [s.product_id, s])));
  };

  const refreshOrders = async (signal) => {
    if (!token) return;
    const list = await api('/orders', { token, signal });
    setOrders(list);
    setSelected((old) => (old ? list.find((o) => o.id === old.id) || old : list[0] || null));
  };

  useEffect(() => {
    const ctrl = new AbortController();
    let running = false;
    const tick = async () => {
      if (running) return;
      running = true;
      try {
        await refreshPublic(ctrl.signal);
        await refreshOrders(ctrl.signal);
        setLoading(false);
      } catch (e) {
        if (!ctrl.signal.aborted) {
          setLoading(false);
          if (e.status === 401) {
            signOut();
            setError('نشست منقضی شده است. دوباره وارد شوید.');
          } else {
            setError(e.message);
          }
        }
      } finally {
        running = false;
      }
    };
    tick();
    const timer = setInterval(tick, 1800);
    return () => {
      clearInterval(timer);
      ctrl.abort();
    };
  }, [token]);

  const changeQty = (id, q) => {
    keyRef.current = null;
    setCart((old) => ({ ...old, [id]: Math.max(0, Math.min(100, q)) }));
  };

  const cartLines = products
    .filter((p) => (cart[p.id] || 0) > 0)
    .map((p) => ({ product: p, quantity: cart[p.id] }));

  const count = cartLines.reduce((sum, line) => sum + line.quantity, 0);
  const total = cartLines.reduce((sum, line) => sum + line.quantity * line.product.unit_price, 0);

  function signOut() {
    sessionStorage.removeItem('shop-session');
    setSession(null);
    setOrders([]);
    setSelected(null);
    setCart({});
    keyRef.current = null;
  }

  async function authenticate(e) {
    e.preventDefault();
    setBusy(true);
    setError('');
    setNotice('');
    try {
      const data = await api(`/auth/${register ? 'register' : 'login'}`, {
        method: 'POST',
        body: { email, password },
      });
      sessionStorage.setItem('shop-session', JSON.stringify(data));
      setSession(data);
      setPassword('');
      setNotice(register ? 'حساب آزمایشی ساخته شد و وارد شدید' : 'ورود با موفقیت انجام شد');
    } catch (e) {
      setError(e.message);
    } finally {
      setBusy(false);
    }
  }

  async function checkout() {
    if (!token || !count) return;
    setBusy(true);
    setError('');
    setNotice('');
    try {
      const items = cartLines.map(({ product, quantity }) => ({
        product_id: product.id,
        quantity,
      }));
      keyRef.current ||= crypto.randomUUID();
      const o = await api('/orders', {
        method: 'POST',
        token,
        key: keyRef.current,
        body: { items },
      });
      setSelected(o);
      setOrders((old) => [o, ...old.filter((x) => x.id !== o.id)]);
      setCart({});
      keyRef.current = null;
      setNotice('سفارش ثبت شد و برای رزرو موجودی به صف RabbitMQ رفت');
    } catch (e) {
      setError(e.message);
    } finally {
      setBusy(false);
    }
  }

  async function pay(outcome) {
    if (!selected) return;
    setBusy(true);
    setError('');
    try {
      await api(`/payments/${selected.id}/simulate`, {
        method: 'POST',
        token,
        body: { outcome },
      });
      setNotice('نتیجه آزمایشی پرداخت ثبت شد؛ وضعیت سفارش خودکار به‌روز می‌شود');
      await refreshOrders();
    } catch (e) {
      setError(e.message);
    } finally {
      setBusy(false);
    }
  }

  const stepIndex = SAGA_STEPS.findIndex(([id]) => id === selected?.status);
  const avatarLetter = session?.email ? session.email.slice(0, 1).toUpperCase() : '';

  return (
    <>
      <header className="topbar">
        <div className="topbar-inner">
          <div className="brand">
            <span className="logo">
              <Icon name="layers" size={18} />
            </span>
            <div className="brand-text">
              <strong>فروشگاه آموزشی</strong>
              <small>Go · DDD · SQLite · Microservices</small>
            </div>
          </div>

          <div className="user-area">
            {session ? (
              <>
                <div className="user-chip">
                  <span className="user-avatar">{avatarLetter}</span>
                  <bdi className="user-email">{session.email}</bdi>
                </div>
                <button className="secondary compact" onClick={signOut}>
                  <Icon name="logout" size={16} />
                  خروج
                </button>
              </>
            ) : (
              <span className="env-badge">
                <i className="env-dot" aria-hidden="true" />
                محیط آزمایشی محلی
              </span>
            )}
          </div>
        </div>
      </header>

      <main className="container">
        <section className="hero">
          <div className="hero-copy">
            <span className="eyebrow">DEMO / DISTRIBUTED CHECKOUT</span>
            <h1>از انتخاب محصول تا تأیید سفارش، در پنج سرویس مستقل</h1>
            <p>
              محصول انتخاب کنید، رزرو موجودی و نتیجه پرداخت آزمایشی را امتحان کنید و پیشرفت
              مرحله‌به‌مرحله Saga را ببینید.
            </p>
          </div>

          <div className="arch-card" aria-label="معماری سرویس‌ها">
            <div className="arch-top">
              <div className="arch-node">
                <span>React UI</span>
                <span className="arch-port">:3220</span>
              </div>
              <span className="arch-arrow">
                <Icon name="arrow-right" size={16} />
              </span>
              <div className="arch-node gateway">
                <span>Gateway</span>
                <span className="arch-port">:7080</span>
              </div>
            </div>
            <div className="arch-divider">HTTP · gRPC :7090 · RabbitMQ</div>
            <div className="arch-services">
              {SERVICES.map(([name, port]) => (
                <div className="arch-svc" key={name}>
                  <strong>{name}</strong>
                  <span>:{port}</span>
                </div>
              ))}
            </div>
          </div>
        </section>

        {(error || notice) && (
          <div className="alerts">
            {error && (
              <div role="alert" className="alert error">
                <div className="alert-body">
                  <Icon name="alert" size={18} />
                  <span>{error}</span>
                </div>
                <button className="alert-close" onClick={() => setError('')} aria-label="بستن پیام خطا">
                  <Icon name="x" size={16} />
                </button>
              </div>
            )}
            {notice && (
              <div className="alert">
                <div className="alert-body">
                  <Icon name="info" size={18} />
                  <span>{notice}</span>
                </div>
                <button className="alert-close" onClick={() => setNotice('')} aria-label="بستن اعلان">
                  <Icon name="x" size={16} />
                </button>
              </div>
            )}
          </div>
        )}

        {!session && (
          <section className="panel auth">
            <div className="auth-intro">
              <div className="segmented" role="tablist" aria-label="حالت احراز هویت">
                <button
                  type="button"
                  role="tab"
                  aria-selected={register}
                  className={register ? 'active' : ''}
                  onClick={() => {
                    setRegister(true);
                    setError('');
                  }}
                >
                  ثبت‌نام
                </button>
                <button
                  type="button"
                  role="tab"
                  aria-selected={!register}
                  className={!register ? 'active' : ''}
                  onClick={() => {
                    setRegister(false);
                    setError('');
                  }}
                >
                  ورود
                </button>
              </div>
              <h2>{register ? 'ساخت حساب آزمایشی' : 'ورود به حساب'}</h2>
              <p>برای ثبت سفارش و مشاهده وضعیت پرداخت به توکن JWT نیاز است.</p>
            </div>

            <form className="auth-form" onSubmit={authenticate}>
              <label className="field">
                ایمیل
                <input
                  dir="ltr"
                  type="email"
                  autoComplete="email"
                  required
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="demo@example.com"
                />
              </label>
              <label className="field">
                رمز عبور
                <input
                  dir="ltr"
                  type="password"
                  autoComplete={register ? 'new-password' : 'current-password'}
                  minLength={8}
                  required
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="حداقل ۸ کاراکتر"
                />
              </label>
              <button disabled={busy}>{register ? 'ساخت حساب' : 'ورود'}</button>
            </form>
          </section>
        )}

        <div className="shop-layout">
          <section>
            <div className="section-head">
              <h2>کاتالوگ محصولات</h2>
              <span className="section-tag">Catalog + Inventory</span>
            </div>

            <div className="products">
              {loading && [0, 1, 2].map((i) => <div className="skeleton" key={i} />)}
              {!loading &&
                products.map((p) => {
                  const s = stock[p.id];
                  const q = cart[p.id] || 0;
                  const ratio = s && s.on_hand > 0 ? Math.max(0, Math.min(1, s.available / s.on_hand)) : 0;
                  const barClass = !s || s.available === 0 ? 'empty' : s.available <= 2 ? 'low' : '';
                  return (
                    <article className="product-card" key={p.id}>
                      <div className="product-icon">
                        <Icon name={p.id} size={22} />
                      </div>

                      <div className="product-info">
                        <div className="product-head">
                          <h3>{p.name}</h3>
                          <span className="sku-badge">{p.sku}</span>
                        </div>
                        <div className="product-price num">{money(p.unit_price)}</div>
                        {s ? (
                          <div className="stock-row">
                            <div className={`stock-bar ${barClass}`}>
                              <i style={{ transform: `scaleX(${ratio})` }} />
                            </div>
                            <div className="stock-meta num">
                              <span>
                                آزاد <strong>{number(s.available)}</strong>
                              </span>
                              <span>
                                رزرو <strong>{number(s.reserved)}</strong>
                              </span>
                              <span>
                                واقعی <strong>{number(s.on_hand)}</strong>
                              </span>
                            </div>
                          </div>
                        ) : (
                          <span className="stock-meta">موجودی نامشخص</span>
                        )}
                      </div>

                      <div className="quantity">
                        <button
                          type="button"
                          onClick={() => changeQty(p.id, q - 1)}
                          disabled={q === 0}
                          aria-label={`کاهش تعداد ${p.name}`}
                        >
                          <Icon name="minus" size={14} />
                        </button>
                        <input
                          className="num"
                          aria-label={`تعداد ${p.name}`}
                          type="number"
                          min="0"
                          max="100"
                          value={q}
                          onChange={(e) => changeQty(p.id, Math.trunc(Number(e.target.value) || 0))}
                        />
                        <button
                          type="button"
                          onClick={() => changeQty(p.id, q + 1)}
                          disabled={q >= 100}
                          aria-label={`افزایش تعداد ${p.name}`}
                        >
                          <Icon name="plus" size={14} />
                        </button>
                      </div>
                    </article>
                  );
                })}
            </div>

            <p className="hint">
              برای آزمایش خطای کمبود موجودی در Saga می‌توانید تعدادی بیشتر از موجودی آزاد انتخاب کنید.
            </p>
          </section>

          <aside className="panel basket">
            <h2>سفارش جدید</h2>

            {cartLines.length > 0 ? (
              <ul className="basket-items">
                {cartLines.map(({ product, quantity }) => (
                  <li key={product.id}>
                    <span className="num">
                      {product.name} × {number(quantity)}
                    </span>
                    <b className="num">{money(product.unit_price * quantity)}</b>
                  </li>
                ))}
              </ul>
            ) : (
              <div className="basket-empty">هنوز محصولی انتخاب نشده است</div>
            )}

            <div className="basket-summary">
              <div className="metric">
                <span>تعداد کل</span>
                <b className="num">{number(count)}</b>
              </div>
              <div className="metric total">
                <span>مجموع تقریبی</span>
                <b className="num">{money(total)}</b>
              </div>
            </div>

            <p className="hint">قیمت قطعی در Order Service از طریق gRPC دریافت می‌شود.</p>

            <button disabled={!token || !count || busy} onClick={checkout}>
              {busy ? 'در حال ثبت...' : 'ثبت سفارش'}
            </button>
            {!token && <span className="basket-note">برای ثبت سفارش ابتدا وارد حساب شوید</span>}
          </aside>
        </div>

        {session && (
          <section className="panel">
            <div className="section-head">
              <h2>سفارش‌ها و وضعیت Saga</h2>
              <span className="section-tag">Order + Payment + Inventory</span>
            </div>

            {orders.length === 0 ? (
              <div className="orders-empty">هنوز سفارشی ثبت نکرده‌اید</div>
            ) : (
              <div className="order-layout">
                <div className="order-list">
                  {orders.map((o) => {
                    const isLive = IN_FLIGHT.has(o.status);
                    return (
                      <button
                        type="button"
                        className={`order-row ${selected?.id === o.id ? 'active' : ''}`}
                        key={o.id}
                        onClick={() => {
                          setSelected(o);
                          setNotice('');
                        }}
                      >
                        <div className="order-row-top">
                          <bdi className="order-id">#{o.id.slice(0, 8)}</bdi>
                          <span className={`status-badge ${o.status} ${isLive ? 'live' : ''}`}>
                            <i className="status-dot" aria-hidden="true" />
                            {STATUS_LABELS[o.status]}
                          </span>
                        </div>
                        <span className="order-row-price num">{money(o.total)}</span>
                      </button>
                    );
                  })}
                </div>

                {selected && (
                  <div className="order-detail">
                    <div className="section-head">
                      <h3>جزئیات سفارش</h3>
                      <span
                        className={`status-badge ${selected.status} ${
                          IN_FLIGHT.has(selected.status) ? 'live' : ''
                        }`}
                      >
                        <i className="status-dot" aria-hidden="true" />
                        {STATUS_LABELS[selected.status]}
                      </span>
                    </div>

                    {selected.status === 'cancelled' || selected.status === 'cancelling' ? (
                      <div className="cancel-banner">
                        <Icon name="alert" size={18} />
                        <span>
                          {selected.reason || 'سفارش لغو شده و موجودی رزروشده آزاد می‌شود.'}
                        </span>
                      </div>
                    ) : (
                      <div className="steps" aria-label="مراحل Saga">
                        {SAGA_STEPS.map(([id, label], i) => {
                          const isDone = selected.status === 'confirmed' || i < stepIndex;
                          const isCurrent = selected.status !== 'confirmed' && i === stepIndex;
                          return (
                            <div
                              key={id}
                              className={`step ${isDone ? 'done' : isCurrent ? 'current' : ''}`}
                            >
                              <span className="step-circle num">
                                {isDone ? <Icon name="check" size={14} /> : number(i + 1)}
                              </span>
                              <span>{label}</span>
                            </div>
                          );
                        })}
                      </div>
                    )}

                    <ul className="order-items">
                      {selected.items.map((i) => (
                        <li key={i.product_id}>
                          <span>
                            {i.name} <span className="qty num">× {number(i.quantity)}</span>
                          </span>
                          <b className="num">{money(i.unit_price * i.quantity)}</b>
                        </li>
                      ))}
                      <li className="order-total">
                        <span>مبلغ کل</span>
                        <span className="num">{money(selected.total)}</span>
                      </li>
                    </ul>

                    {selected.status === 'awaiting_payment' && selected.payment_ready ? (
                      <div className="pay-actions">
                        <button disabled={busy} onClick={() => pay('success')}>
                          <Icon name="check" size={16} />
                          پرداخت موفق (آزمایشی)
                        </button>
                        <button className="danger" disabled={busy} onClick={() => pay('failure')}>
                          <Icon name="x" size={16} />
                          پرداخت ناموفق
                        </button>
                      </div>
                    ) : (
                      !FINISHED(selected) && (
                        <p className="hint">
                          در انتظار دریافت رویداد از سرویس‌ها؛ وضعیت به‌صورت خودکار به‌روز می‌شود.
                        </p>
                      )
                    )}

                    <div className="order-meta">
                      <span>{selected.status}</span>
                      <span>·</span>
                      <bdi>{selected.id}</bdi>
                    </div>
                  </div>
                )}
              </div>
            )}
          </section>
        )}
      </main>

      <footer className="footer">
        محیط محلی و آموزشی — بدون تراکنش بانکی واقعی یا ذخیره اطلاعات کارت
      </footer>
    </>
  );
}

createRoot(document.getElementById('root')).render(<App />);
