# Datos de prueba

La base de Docker (`make db-up`) trae el esquema v15 de `nexora-api` y estos datos
(definidos en [`db/seed/seed.sql`](../db/seed/seed.sql)). **Todo es ficticio.**

Las fechas son **relativas al día en que se crea el contenedor**: siempre hay datos de los
últimos 6 meses y del mes en curso. Si pasan semanas y los datos se ven viejos, o si ensuciaste
la base probando escrituras: `make db-reset`.

## Usuarios

Contraseña de los tres: **`Nexora123!`**

| Email | Estado | Id | Para qué |
|---|---|---|---|
| `ana@nexora.test` | ACTIVE | `a0000000-0000-4000-8000-000000000001` | Usuaria principal, con 6 meses de historia |
| `beto@nexora.test` | ACTIVE | `b0000000-0000-4000-8000-000000000001` | Probar que Ana **no** ve lo de Beto (404) |
| `carla@nexora.test` | DISABLED | `c0000000-0000-4000-8000-000000000001` | El login debe rechazarla (401) |

```bash
curl -s localhost:3015/api/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"ana@nexora.test","password":"Nexora123!"}' | jq -r .accessToken
```

## Cuentas de Ana

| Id | Nombre | Tipo | Moneda | Notas |
|---|---|---|---|---|
| `10000000-0000-4000-8000-000000000001` | Nómina BBVA | DEBIT | MXN | Recibe la nómina; de aquí salen pagos y transferencias |
| `10000000-0000-4000-8000-000000000002` | Ahorro Nu | SAVINGS | MXN | Recibe transferencias mensuales |
| `10000000-0000-4000-8000-000000000003` | Cuenta en dólares | DEBIT | **USD** | Prueba la conversión a MXN (tipo de cambio sembrado: 17.85) |
| `10000000-0000-4000-8000-000000000004` | AFORE Sura | AFORE | MXN | No suma al disponible; no puede pagar tarjetas |
| `10000000-0000-4000-8000-000000000005` | PPR GBM | PPR | MXN | Ídem |
| `10000000-0000-4000-8000-000000000006` | Banamex Oro | CREDIT_CARD | MXN | Tarjeta `20000000-…-000000000001` |
| `10000000-0000-4000-8000-000000000007` | Nu Tarjeta | CREDIT_CARD | MXN | Tarjeta `20000000-…-000000000002` |
| `10000000-0000-4000-8000-000000000008` | Cuenta vieja HSBC | DEBIT | MXN | **ARCHIVED**: no admite movimientos nuevos |

Cuenta de Beto: `10000000-0000-4000-8000-0000000000b1` (Débito Santander).

Los saldos se calculan al sembrar como *saldo de apertura + suma de `balance_effect`*, así que
siempre cuadran con el ledger: si tu código cambia un saldo sin el movimiento correspondiente
(o al revés), lo notarás comparando ambos.

## Tarjetas de crédito

| Id | Tarjeta | Límite | Corte | Pago | Escenario |
|---|---|---|---|---|---|
| `20000000-0000-4000-8000-000000000001` | Banamex Oro | 60,000 | 27 | 7 | Pago en el mes **siguiente** al corte; tiene **periodo de gracia** (entre el 28 y el 7) |
| `20000000-0000-4000-8000-000000000002` | Nu Tarjeta | 25,000 | 1 | 11 | Día de pago **mayor** al de corte: el pago cae en el mismo mes |

Hay compras en Banamex el día 28 de cada mes (después del corte) para probar que pertenecen al
ciclo siguiente.

## Categorías de Ana

| Id (sufijo) | Nombre | Tipo | Estado |
|---|---|---|---|
| `…001` | Salario | INCOME | ACTIVE |
| `…002` | Freelance | INCOME | ACTIVE |
| `…003` | Intereses | INCOME | ACTIVE |
| `…010` | Supermercado | EXPENSE | ACTIVE |
| `…011` | Restaurantes | EXPENSE | ACTIVE |
| `…012` | Transporte | EXPENSE | ACTIVE |
| `…013` | Servicios | EXPENSE | ACTIVE |
| `…014` | Entretenimiento | EXPENSE | ACTIVE |
| `…015` | Salud | EXPENSE | ACTIVE |
| `…016` | Educación | EXPENSE | ACTIVE |
| `…017` | Útiles escolares | EXPENSE | ACTIVE — prueba el orden en español |
| `…018` | Viajes | EXPENSE | **ARCHIVED** |

Prefijo completo: `30000000-0000-4000-8000-000000000XXX`. Beto: `…0b1` Sueldo, `…0b2` Comida.

Orden esperado de `GET /categories`: Educación, Entretenimiento, Freelance, Intereses, Restaurantes,
Salario, Salud, Servicios, Supermercado, Transporte, **Útiles escolares**, Viajes.

## Movimientos

~150 movimientos de Ana en 6 meses: nómina quincenal, despensa, Uber, luz, intereses, freelance
ocasional, gastos en USD, compras con ambas tarjetas, transferencia mensual a ahorro, pagos de
tarjeta, un movimiento **sin categoría** ("Retiro en cajero") y movimientos con fecha de **hoy**.

## Planes a meses

| Id | Tarjeta | Comercio | Tipo | Monto | Cuotas | Estado |
|---|---|---|---|---|---|---|
| `50000000-0000-4000-8000-000000000001` | Banamex | Liverpool | MSI | 18,000 | 12 | ACTIVE, varias cuotas pagadas |
| `50000000-0000-4000-8000-000000000002` | Nu | Mercado Libre | MCI 1.5 % | 6,000 (+540 interés) | 6 | ACTIVE |
| `50000000-0000-4000-8000-000000000003` | Banamex | Sanborns | MSI | 2,400 | 3 | **COMPLETED** |

## Cargos programados

| Id (sufijo) | Nombre | Cuenta | Frecuencia | Estado | Escenario |
|---|---|---|---|---|---|
| `…001` | Netflix | Banamex | Mensual, día 15 | ACTIVE | Genera `CREDIT_CARD_PURCHASE` |
| `…002` | Internet Telmex | Nómina | Mensual, día 10 | ACTIVE | Genera `EXPENSE` |
| `…003` | Amazon Prime | Nu | Anual | ACTIVE | Frecuencia anual |
| `…004` | Gimnasio Smart Fit | Nómina | Mensual, **día 31** | **PAUSED** | Cae el 30 en meses de 30 días |
| `…005` | Spotify (promo 3 meses) | Banamex | Mensual, día 2 | **FINISHED** | Con fecha de fin ya pasada |
| `…006` | Revista digital | Nómina | Mensual, día 1 | **CANCELLED** | Baja lógica, nunca generó nada |

Prefijo: `40000000-0000-4000-8000-000000000XXX`. Los movimientos generados tienen `scheduled_charge_id`.

## Presupuestos (mes en curso)

| Id (sufijo) | Categoría | Monto | Estado esperado |
|---|---|---|---|
| `…001` | General | 25,000 | según el día del mes |
| `…002` | Supermercado | 7,000 | según el día del mes |
| `…003` | Restaurantes | 800 | **NEAR_LIMIT** o EXCEEDED |
| `…004` | Transporte | 1,500 | **EXCEEDED** |

Prefijo: `60000000-0000-4000-8000-000000000XXX`.

## Otros

- **Tipos de cambio:** USD 17.85 y EUR 19.40, frescos al sembrar (caducan en 24 h; después tu código
  intentará refrescarlos con Frankfurter).
- **Notificaciones:** 3 de ejemplo (una leída). `GET /notifications` generará más al vuelo.
- **Auditoría:** una fila por operación de negocio (una por transferencia, no una por pierna).
- **SAT:** 3 CFDI recibidos (uno `CANCELADO`) y una contraparte, usando los **RFC públicos de prueba
  del SAT** (`EKU9003173C9`, `XOJI740919U48`). No hay e.firma sembrada.
- **Vacías a propósito:** `refresh_tokens`, `password_reset_codes`, `idempotency_records`,
  `sat_certificate`, `sat_download_request` — las llenará tu código.

## Conexión

| Dato | Valor |
|---|---|
| Host / puerto | `localhost:5433` (solo `127.0.0.1`) |
| Base / usuario / contraseña | `nexora` / `nexora` / `nexora` |
| URL | `postgres://nexora:nexora@localhost:5433/nexora?sslmode=disable` |
| Versión de migraciones | 15 (tabla `schema_migrations` de golang-migrate) |
