# Análisis de `nexora-api` (Kotlin / Spring Boot)

Radiografía del API que vas a migrar. Es la referencia "de negocio": cuando una
tarea diga *"igual que en Kotlin"*, aquí está el resumen y abajo de cada módulo
el archivo fuente exacto en `../nexora-api/src/main/kotlin/com/nexora/api/`.

> **El contrato manda.** [`contrato/openapi-v1.yaml`](./contrato/openapi-v1.yaml)
> es el contrato completo de `/api/v1` (copiado de `nexora-api/openapi/`). Web,
> Android y watch-companion lo consumen: la versión en Go debe responder **lo mismo**
> (rutas, códigos HTTP, nombres de campos, formatos) para poder reemplazar a la de
> Kotlin sin tocar a los clientes.

## 1. Números

| Concepto | Valor |
|---|---|
| Código de producción | ~9,600 líneas de Kotlin en 121 archivos |
| Paquetes | 18 (incluye `common` y `config`) |
| Endpoints | 60 bajo `/api/v1` + `/actuator/health` |
| Tablas | 18 (15 migraciones Flyway) |
| Pruebas | 33 archivos (integración con Testcontainers + unitarias) |
| Jobs programados | 3 (notificaciones 8:00, cargos programados 00:05, sincronización SAT 3:00) |
| Integraciones externas | Frankfurter (tipos de cambio), Resend (email), Web Service SAT (SOAP + XML firmado) |

## 2. Arquitectura

Monolito modular. Cada módulo tiene `domain/` (entidad JPA, repositorio, servicio con
las reglas) y `web/` (controlador REST + DTOs). Los módulos se referencian **por id**
(`userId: UUID`), no con relaciones JPA, para mantenerlos desacoplados.

```text
                   ┌────────────┐
                   │   common   │  ApiError, excepciones de dominio, filtros
                   └─────┬──────┘  (Idempotency-Key, rate limit)
   ┌──────────┬──────────┼──────────────┬─────────────┐
 user ──► auth       category        account ──► exchangerate
                          │              │
                          └──► transaction ◄──┘ ──► audit
                                   │
                    creditcard ◄───┤
                        │          │
                   installment ◄───┘
                        │
       ┌────────────────┼───────────────┬─────────────┐
     budget     notification       dashboard     scheduledcharge
                                    report            sat (aislado)
```

### Dependencias entre servicios (quién llama a quién)

| Servicio | Depende de |
|---|---|
| `UserService` | `UserRepository`, `PasswordEncoder` |
| `AuthService` | users, refresh tokens, códigos de reset, JWT, `EmailSender` |
| `CategoryService` | — |
| `AccountService` | `ExchangeRateService` |
| `TransactionService` | `AccountService`, `CategoryService`, `AuditLogService` |
| `CreditCardService` | `AccountService`, `BillingCycleCalculator` |
| `InstallmentPlanService` | `CreditCardService`, `TransactionService`, `BillingCycleCalculator`, `AuditLogService` |
| `CardPaymentScheduleService` | `CreditCardService`, `InstallmentPlanService`, transacciones |
| `BudgetService` | `CategoryService`, `AccountService`, transacciones, `ExchangeRateService` |
| `NotificationService` | tarjetas, `CardPaymentScheduleService`, MSI, `BudgetService` |
| `DashboardService` | casi todo lo anterior |
| `ScheduledChargeService` | `TransactionService`, cuentas, categorías, notificaciones, auditoría |
| `Sat*` | certificados, cifrado, cliente SOAP, CFDI, notificaciones |

> 💡 **Lección Go anticipada:** Go **prohíbe los ciclos de imports** entre paquetes.
> En Kotlin, `TransactionController` usa `InstallmentPlanService` para no crear un
> ciclo `TransactionService ↔ InstallmentPlanService`. En Go lo resolverás con
> **interfaces pequeñas definidas del lado del consumidor**.

## 3. Endpoints por módulo

| Módulo | Endpoints | Público |
|---|---|---|
| health | `GET /actuator/health` | sí |
| users | `POST /users` · `GET /users/me` | `POST` sí |
| auth | `POST /auth/login` · `/refresh` · `/logout` · `/forgot-password` · `/reset-password` | sí |
| categories | `POST` · `GET` · `PATCH /{id}` · `POST /{id}/archive` · `POST /{id}/activate` | no |
| accounts | `POST` · `GET` · `GET /{id}` · `PUT /{id}` · `GET /summary` | no |
| transactions | `POST` · `GET ?accountId=` · `PUT /{id}` · `DELETE /{id}` | no |
| transfers | `POST /transfers` | no |
| audit-log | `GET /audit-log?limit=` | no |
| reports | `GET /reports?from=&to=&accountId=&type=` | no |
| credit-cards | `POST` · `GET` · `GET /{id}` · `PUT /{id}` · `POST /{id}/purchases` · `PUT /{id}/purchases/{txId}` · `POST /{id}/payments` | no |
| installment-plans | `POST /credit-cards/{id}/installment-plans` · `GET` (idem) · `GET /installment-plans/{id}` · `PUT /installment-plans/{id}` · `POST /installment-plans/{id}/installments/{iid}/pay` | no |
| budgets | `POST` · `GET ?month=` · `GET /{id}?month=` · `PUT /{id}` · `DELETE /{id}` | no |
| notifications | `GET ?unreadOnly=` · `POST /{id}/read` · `POST /read-all` | no |
| dashboard | `GET /dashboard?month=yyyy-MM` | no |
| scheduled-charges | `POST` · `GET ?accountId=` · `GET /{id}` · `PUT /{id}` · `POST /{id}/pause` · `POST /{id}/resume` · `DELETE /{id}` | no |
| sat | `POST/GET/DELETE /certificate` · `POST /sync` · `GET /invoices` · `GET /invoices/{id}/xml` · `GET /invoices/{id}/pdf` · `POST /invoices/recalcular-iva` · `GET/POST /contrapartes` · `DELETE /contrapartes/{id}` | no |

(Todas las rutas van bajo `/api/v1`.)

## 4. Reglas transversales (aplican a TODO)

1. **Propiedad = 404, nunca 403.** Si Ana pide la cuenta de Beto, la respuesta es
   `404 "Cuenta no encontrada."`, igual que si no existiera. Nunca se revela que existe.
2. **Formato de error uniforme** (`ApiError`):
   ```json
   {"timestamp":"2026-12-04T00:17:44.164Z","status":404,"error":"Not Found",
    "message":"Cuenta no encontrada.","path":"/api/v1/accounts/…","fieldErrors":[]}
   ```
   | Excepción Kotlin | HTTP |
   |---|---|
   | `NotFoundException` | 404 |
   | `BusinessRuleException` | 400 |
   | `ConflictException` | 409 |
   | `UnauthorizedException` | 401 |
   | `ForbiddenException` | 403 |
   | Validación de DTO (`@Valid`) | 400, `message: "La solicitud contiene datos inválidos."` + `fieldErrors[{field, message}]` |
3. **Dinero = `NUMERIC(19,4)` / `BigDecimal`**. Nunca `float64`. En JSON sale como
   número (`25000.0000`), no como string.
4. **Signo del saldo:** `amount` siempre > 0; `balanceEffect` con signo (+ entra, − sale).
   En una tarjeta de crédito, saldo negativo = deuda.
5. **Moneda base MXN.** Disponible, patrimonio, presupuestos y dashboard convierten
   cada cuenta a MXN con `ExchangeRateService` (caché en BD de 24 h, respaldo 1:1).
6. **Zona horaria `America/Mexico_City`** para calcular "hoy" y "este mes".
7. **Auditoría en la misma transacción** que la operación auditada (si la operación
   se revierte, la fila de `audit_log` también).
8. **Idempotency-Key** (header opcional en cualquier `POST` autenticado): repetir la
   misma key con el mismo cuerpo devuelve la respuesta guardada; con otro cuerpo, 409.
9. **Rate limit por IP** en login, registro (10/min), forgot-password (3/15 min) y
   reset-password (5/15 min) → 429.
10. **CORS** para la SPA (`CORS_ALLOWED_ORIGINS`).

## 5. Reglas de negocio por módulo (resumen)

### users / auth (`user/`, `auth/`)
- Registro: email único sin distinguir mayúsculas (409 si existe), se guarda en minúsculas,
  BCrypt, contraseña ≥ 8.
- Login: 401 `"Email o contraseña inválidos."` si no existe, está `DISABLED` o no coincide.
- Access token: JWT HS256, `iss=nexora-api`, `sub=userId`, `jti` aleatorio, 15 min.
- Refresh token: 32 bytes aleatorios en base64url; en BD solo su **SHA-256 en base64**;
  30 días; **rotación**: usarlo lo revoca y emite otro; reusar uno revocado → 401.
- Forgot/reset password: OTP de 6 dígitos guardado con BCrypt, 10 min, máx. intentos,
  respuesta idéntica exista o no el email; al resetear se revocan todos los refresh tokens.

### categories (`category/`)
- Tipo `INCOME`/`EXPENSE` inmutable. Archivar ≠ borrar. Listado en orden alfabético
  **en español** (collator `es-MX`, `"Útiles"` va antes que `"Viajes"`), incluye archivadas.

### accounts / exchangerate (`account/`, `exchangerate/`)
- Tipos `DEBIT, SAVINGS, CREDIT_CARD, AFORE, PPR`. Tipo, moneda y saldo no se editan.
- `summary`: suma de cuentas con `includeInAvailableBalance` / `includeInNetWorth` convertidas a MXN.
- Tipo de cambio: Frankfurter `GET /latest?from=USD&to=MXN`; caché con upsert; si falla,
  último valor conocido; si nunca hubo, 1.

### transactions / transfers (`transaction/`)
- `POST /transactions` solo `INCOME`/`EXPENSE`; la categoría debe ser del mismo tipo y estar activa.
- Transferencia y pago de tarjeta = **dos filas** con el mismo `transfer_group_id`.
- Editar solo `INCOME`/`EXPENSE` (ajusta el saldo por la diferencia).
- Borrar: `TRANSFER` borra las dos piernas; `CREDIT_CARD_PAYMENT` no se puede borrar;
  compra ligada a un plan MSI tampoco (se borra desde el plan).

### creditcard (`creditcard/`)
- Crear tarjeta = crear `Account` tipo `CREDIT_CARD` (no suma al disponible) + fila en `credit_cards`.
- `BillingCycleCalculator`: fecha de corte, fecha límite de pago, **periodo de gracia**
  (el algoritmo más delicado del sistema; tiene pruebas unitarias en Kotlin).
- Pago: no desde otra tarjeta ni desde AFORE/PPR; marca como pagadas las cuotas MSI vencidas.
- `CardPaymentScheduleService`: cuánto y cuándo toca pagar (excluye cuotas futuras y compras posteriores al corte).

### installment (`installment/`)
- MSI si tasa = 0, MCI si > 0. Interés = monto × tasa/100 × cuotas. Cuota regular truncada a 4
  decimales (`RoundingMode.DOWN`), la última absorbe el residuo. 2–60 cuotas.
- Con cuotas pagadas solo se editan comercio, categoría, descripción, referencia.

### budget (`budget/`)
- Uno general (`category_id NULL`) y uno por categoría de gasto. Estado calculado:
  `EXCEEDED` si gastado > monto, `NEAR_LIMIT` si ≥ 80 %, si no `OK`.
- Gasto = `EXPENSE` + `CREDIT_CARD_PURCHASE` del mes, convertido a MXN.

### notification (`notification/`)
- Se generan **al vuelo** en cada `GET` y por un job diario (8:00). Deduplicación por
  `(user, type, related_entity_id, for_date)`.
- Tipos: pago de tarjeta (hoy / en ≤ 3 días), cuota MSI por vencer, presupuesto 80 % / excedido
  (una vez por mes), cargo programado registrado/fallido, SAT sincronizado/fallido.

### dashboard / report (`dashboard/`, `report/`)
- Dashboard: disponible, patrimonio, ingresos/gastos del mes (+ por categoría), deuda y crédito
  disponible, próximos pagos, compromiso mensual MSI, evolución de 6 meses ("rebobinando" el
  patrimonio desde hoy), últimos movimientos.
- Reporte: totales y desgloses por categoría y por mes en un rango de fechas.

### scheduledcharge (`scheduledcharge/`)
- Regla mensual o anual que genera movimientos reales. Cursor `next_run_date`; el job
  procesa `while next_run_date <= hoy`, con `SELECT … FOR UPDATE`. Día 31 → último día del mes.
- Estados `ACTIVE → PAUSED ⇄ ACTIVE`, `FINISHED` (pasó `end_date`), `CANCELLED` (baja lógica).

### sat (`sat/`) — el módulo más complejo
- Guarda la e.firma (certificado + llave privada + contraseña) con **envelope encryption**
  AES-256-GCM. Habla SOAP con el Web Service de Descarga Masiva del SAT: autenticación con
  XML firmado (XMLDSig), solicitud, verificación, descarga de paquetes ZIP; parsea CFDI 4.0
  y genera su PDF con QR. Está aislado: nada más depende de él.

## 6. Trampas de compatibilidad Kotlin → Go

| Tema | Kotlin hace… | En Go cuidado con… |
|---|---|---|
| `BigDecimal` en JSON | número `25000.0000` | `shopspring/decimal` serializa como **string** por defecto (`decimal.MarshalJSONWithoutQuotes = true`) |
| `Instant` | `"2026-12-04T00:17:44.164076845Z"` (UTC) | `time.Time` sale con offset local; normaliza a UTC |
| `LocalDate` | `"2026-12-03"` | `time.Time` no tiene "solo fecha": tipo propio con `MarshalJSON` |
| `YearMonth` | `"2026-12"` | ídem, tipo propio |
| Campos `null` | se envían como `null` | no uses `omitempty` donde Kotlin manda `null`; usa punteros |
| Listas vacías | `[]` | un `nil` slice sale como `null` → inicializa con `[]T{}` |
| 401 sin token | Spring Security responde 401 **sin cuerpo** + `WWW-Authenticate: Bearer` | tu middleware |
| Enum desconocido en request | 400 | valida tú los valores |
| Orden en español | `Collator(es-MX)` | `golang.org/x/text/collate` |
| Fechas de "hoy" | JVM con `America/Mexico_City` | `time.LoadLocation` + reloj inyectable para pruebas |
| Transacciones | `@Transactional` implícito | explícitas: `pool.Begin(ctx)` / `defer tx.Rollback(ctx)` / `tx.Commit(ctx)` |
| Bloqueo optimista | `@Version` en `accounts` | `UPDATE … SET balance = balance + $1, version = version + 1` |
  | mayor a 72 | Devuelve 401 Unatorized esto es un bug al no controlar el error| En go esta corregido este error |



