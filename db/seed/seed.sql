-- =============================================================================
-- Datos de prueba de nexora-api-go
-- =============================================================================
-- Todo es FICTICIO. Las fechas son RELATIVAS a CURRENT_DATE (el día en que se
-- crea el contenedor), así el dashboard, los presupuestos y las notificaciones
-- siempre tienen datos "del mes actual". Si los datos se ven viejos: make db-reset.
--
-- Usuarios (contraseña de los tres: Nexora123!)
--   ana@nexora.test    ACTIVE    — usuaria principal, con datos de 6 meses
--   beto@nexora.test   ACTIVE    — segundo usuario: para probar que Ana NO ve lo de Beto
--   carla@nexora.test  DISABLED  — el login debe rechazarla (401)
--
-- Ver docs/DATOS-DE-PRUEBA.md para la lista de ids y los escenarios que cubre.
-- =============================================================================

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- -----------------------------------------------------------------------------
-- Funciones auxiliares (pg_temp: desaparecen al terminar este script).
-- Replican la lógica de BillingCycleCalculator y ScheduleCalculator de Kotlin.
-- -----------------------------------------------------------------------------

-- Día `d` del mes de `any_day`, recortado al último día del mes (31 -> 28 en febrero).
CREATE FUNCTION pg_temp.day_in_month(any_day date, d int) RETURNS date LANGUAGE sql IMMUTABLE AS $$
    SELECT make_date(
        extract(year FROM any_day)::int,
        extract(month FROM any_day)::int,
        least(d, extract(day FROM (date_trunc('month', any_day) + interval '1 month - 1 day'))::int)
    )
$$;

CREATE FUNCTION pg_temp.next_month(any_day date) RETURNS date LANGUAGE sql IMMUTABLE AS $$
    SELECT (date_trunc('month', any_day) + interval '1 month')::date
$$;

-- BillingCycleCalculator.closingDateOnOrAfter
CREATE FUNCTION pg_temp.closing_on_or_after(closing_day int, d date) RETURNS date LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE
        WHEN d <= pg_temp.day_in_month(d, closing_day) THEN pg_temp.day_in_month(d, closing_day)
        ELSE pg_temp.day_in_month(pg_temp.next_month(d), closing_day)
    END
$$;

-- BillingCycleCalculator.paymentDueDateFor
CREATE FUNCTION pg_temp.payment_due(closing_date date, closing_day int, due_day int) RETURNS date LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE
        WHEN due_day > closing_day THEN pg_temp.day_in_month(closing_date, due_day)
        ELSE pg_temp.day_in_month(pg_temp.next_month(closing_date), due_day)
    END
$$;

-- ScheduleCalculator.firstOnOrAfter
CREATE FUNCTION pg_temp.sched_first(freq text, dom int, moy int, d date) RETURNS date LANGUAGE plpgsql IMMUTABLE AS $$
DECLARE
    c date;
BEGIN
    IF freq = 'MONTHLY' THEN
        c := pg_temp.day_in_month(d, dom);
        IF c >= d THEN RETURN c; END IF;
        RETURN pg_temp.day_in_month(pg_temp.next_month(d), dom);
    END IF;
    c := pg_temp.day_in_month(make_date(extract(year FROM d)::int, moy, 1), dom);
    IF c >= d THEN RETURN c; END IF;
    RETURN pg_temp.day_in_month(make_date(extract(year FROM d)::int + 1, moy, 1), dom);
END
$$;

-- Inserta un movimiento simple (no inserta nada si la fecha es futura). Devuelve su id.
CREATE FUNCTION pg_temp.tx(
    p_account uuid, p_type text, p_amount numeric, p_date date,
    p_category uuid DEFAULT NULL, p_description text DEFAULT NULL,
    p_merchant text DEFAULT NULL, p_scheduled uuid DEFAULT NULL
) RETURNS uuid LANGUAGE plpgsql AS $$
DECLARE
    new_id uuid := gen_random_uuid();
    effect numeric := CASE WHEN p_type = 'INCOME' THEN p_amount ELSE -p_amount END;
BEGIN
    IF p_date > CURRENT_DATE THEN RETURN NULL; END IF;
    INSERT INTO transactions (id, account_id, type, amount, balance_effect, date, description, merchant,
                              category_id, scheduled_charge_id, status, created_at, updated_at)
    VALUES (new_id, p_account, p_type, p_amount, effect, p_date, p_description, p_merchant,
            p_category, p_scheduled, 'POSTED', p_date + time '12:00', p_date + time '12:00');
    RETURN new_id;
END
$$;

-- Transferencia o pago de tarjeta: dos piernas ligadas por transfer_group_id.
CREATE FUNCTION pg_temp.transfer(
    p_from uuid, p_to uuid, p_type text, p_amount numeric, p_date date, p_description text
) RETURNS void LANGUAGE plpgsql AS $$
DECLARE
    grp uuid := gen_random_uuid();
BEGIN
    IF p_date > CURRENT_DATE THEN RETURN; END IF;
    INSERT INTO transactions (id, account_id, type, amount, balance_effect, date, description,
                              transfer_group_id, counter_account_id, status, created_at, updated_at)
    VALUES
        (gen_random_uuid(), p_from, p_type, p_amount, -p_amount, p_date, p_description, grp, p_to, 'POSTED',
         p_date + time '09:00', p_date + time '09:00'),
        (gen_random_uuid(), p_to, p_type, p_amount, p_amount, p_date, p_description, grp, p_from, 'POSTED',
         p_date + time '09:00', p_date + time '09:00');
END
$$;

-- Genera los movimientos vencidos de un cargo programado hasta `p_until`
-- (mismo algoritmo que ScheduledChargeService.postDueOccurrences).
CREATE FUNCTION pg_temp.run_charge(p_id uuid, p_until date) RETURNS void LANGUAGE plpgsql AS $$
DECLARE
    c scheduled_charges%ROWTYPE;
    acc_type text;
BEGIN
    SELECT * INTO c FROM scheduled_charges WHERE id = p_id;
    SELECT type INTO acc_type FROM accounts WHERE id = c.account_id;
    WHILE c.next_run_date IS NOT NULL AND c.next_run_date <= p_until
          AND (c.end_date IS NULL OR c.next_run_date <= c.end_date) LOOP
        IF acc_type = 'CREDIT_CARD' THEN
            PERFORM pg_temp.tx(c.account_id, 'CREDIT_CARD_PURCHASE', c.amount, c.next_run_date,
                               c.category_id, c.description, c.name, c.id);
        ELSE
            PERFORM pg_temp.tx(c.account_id, 'EXPENSE', c.amount, c.next_run_date,
                               c.category_id, coalesce(c.description, c.name), NULL, c.id);
        END IF;
        c.last_run_date := c.next_run_date;
        c.next_run_date := pg_temp.sched_first(c.frequency, c.day_of_month, c.month_of_year, c.last_run_date + 1);
    END LOOP;
    IF c.end_date IS NOT NULL AND c.next_run_date > c.end_date THEN
        c.status := 'FINISHED';
        c.next_run_date := NULL;
    END IF;
    UPDATE scheduled_charges
       SET last_run_date = c.last_run_date, next_run_date = c.next_run_date, status = c.status
     WHERE id = p_id;
END
$$;

-- -----------------------------------------------------------------------------
-- Usuarios
-- -----------------------------------------------------------------------------
INSERT INTO users (id, email, password_hash, display_name, status, created_at, updated_at) VALUES
    ('a0000000-0000-4000-8000-000000000001', 'ana@nexora.test',   crypt('Nexora123!', gen_salt('bf', 10)), 'Ana García',   'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('b0000000-0000-4000-8000-000000000001', 'beto@nexora.test',  crypt('Nexora123!', gen_salt('bf', 10)), 'Beto Ramírez', 'ACTIVE',   now() - interval '150 days', now() - interval '150 days'),
    ('c0000000-0000-4000-8000-000000000001', 'carla@nexora.test', crypt('Nexora123!', gen_salt('bf', 10)), 'Carla Núñez',  'DISABLED', now() - interval '100 days', now() - interval '100 days');

-- -----------------------------------------------------------------------------
-- Categorías (Ana: 3x)  — "Útiles escolares" prueba el orden alfabético en
-- español (con collation "C" quedaría después de "Viajes"); "Viajes" está archivada.
-- -----------------------------------------------------------------------------
INSERT INTO categories (id, user_id, name, type, status, created_at, updated_at) VALUES
    ('30000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'Salario',          'INCOME',  'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('30000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', 'Freelance',        'INCOME',  'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('30000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000001', 'Intereses',        'INCOME',  'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('30000000-0000-4000-8000-000000000010', 'a0000000-0000-4000-8000-000000000001', 'Supermercado',     'EXPENSE', 'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('30000000-0000-4000-8000-000000000011', 'a0000000-0000-4000-8000-000000000001', 'Restaurantes',     'EXPENSE', 'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('30000000-0000-4000-8000-000000000012', 'a0000000-0000-4000-8000-000000000001', 'Transporte',       'EXPENSE', 'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('30000000-0000-4000-8000-000000000013', 'a0000000-0000-4000-8000-000000000001', 'Servicios',        'EXPENSE', 'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('30000000-0000-4000-8000-000000000014', 'a0000000-0000-4000-8000-000000000001', 'Entretenimiento',  'EXPENSE', 'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('30000000-0000-4000-8000-000000000015', 'a0000000-0000-4000-8000-000000000001', 'Salud',            'EXPENSE', 'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('30000000-0000-4000-8000-000000000016', 'a0000000-0000-4000-8000-000000000001', 'Educación',        'EXPENSE', 'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('30000000-0000-4000-8000-000000000017', 'a0000000-0000-4000-8000-000000000001', 'Útiles escolares', 'EXPENSE', 'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('30000000-0000-4000-8000-000000000018', 'a0000000-0000-4000-8000-000000000001', 'Viajes',           'EXPENSE', 'ARCHIVED', now() - interval '200 days', now() - interval '20 days'),
    -- Beto
    ('30000000-0000-4000-8000-0000000000b1', 'b0000000-0000-4000-8000-000000000001', 'Sueldo',           'INCOME',  'ACTIVE',   now() - interval '150 days', now() - interval '150 days'),
    ('30000000-0000-4000-8000-0000000000b2', 'b0000000-0000-4000-8000-000000000001', 'Comida',           'EXPENSE', 'ACTIVE',   now() - interval '150 days', now() - interval '150 days');

-- -----------------------------------------------------------------------------
-- Cuentas. `balance` arranca con el saldo de apertura; al final del script se
-- le suma el efecto de todos los movimientos (así siempre cuadra con el ledger).
-- -----------------------------------------------------------------------------
INSERT INTO accounts (id, user_id, name, type, currency, balance, include_in_available_balance, include_in_net_worth, status, created_at, updated_at) VALUES
    ('10000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'Nómina BBVA',       'DEBIT',       'MXN',  25000, true,  true,  'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('10000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', 'Ahorro Nu',         'SAVINGS',     'MXN',  80000, true,  true,  'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('10000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000001', 'Cuenta en dólares', 'DEBIT',       'USD',   1500, true,  true,  'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('10000000-0000-4000-8000-000000000004', 'a0000000-0000-4000-8000-000000000001', 'AFORE Sura',        'AFORE',       'MXN', 150000, false, true,  'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('10000000-0000-4000-8000-000000000005', 'a0000000-0000-4000-8000-000000000001', 'PPR GBM',           'PPR',         'MXN',  45000, false, true,  'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('10000000-0000-4000-8000-000000000006', 'a0000000-0000-4000-8000-000000000001', 'Banamex Oro',       'CREDIT_CARD', 'MXN',      0, false, true,  'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('10000000-0000-4000-8000-000000000007', 'a0000000-0000-4000-8000-000000000001', 'Nu Tarjeta',        'CREDIT_CARD', 'MXN',      0, false, true,  'ACTIVE',   now() - interval '200 days', now() - interval '200 days'),
    ('10000000-0000-4000-8000-000000000008', 'a0000000-0000-4000-8000-000000000001', 'Cuenta vieja HSBC', 'DEBIT',       'MXN',      0, false, false, 'ARCHIVED', now() - interval '200 days', now() - interval '60 days'),
    -- Beto
    ('10000000-0000-4000-8000-0000000000b1', 'b0000000-0000-4000-8000-000000000001', 'Débito Santander',  'DEBIT',       'MXN',  12000, true,  true,  'ACTIVE',   now() - interval '150 days', now() - interval '150 days');

-- Tarjetas: Banamex (corte 27, pago 7 del mes siguiente → caso de "periodo de gracia")
--           Nu      (corte 1, pago 11 del MISMO mes → día límite > día de corte)
INSERT INTO credit_cards (id, account_id, name, bank, last4, credit_limit, closing_day, payment_due_day, status, created_at, updated_at) VALUES
    ('20000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000006', 'Banamex Oro', 'Banamex', '4821', 60000, 27, 7,  'ACTIVE', now() - interval '200 days', now() - interval '200 days'),
    ('20000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000007', 'Nu Tarjeta',  'Nu',      '9034', 25000, 1,  11, 'ACTIVE', now() - interval '200 days', now() - interval '200 days');

-- Tipos de cambio "frescos" (< 24 h): la app no llama a Frankfurter mientras no caduquen.
INSERT INTO exchange_rates (id, currency, rate_to_base, created_at, updated_at) VALUES
    (gen_random_uuid(), 'USD', 17.850000, now(), now()),
    (gen_random_uuid(), 'EUR', 19.400000, now(), now());

-- -----------------------------------------------------------------------------
-- Movimientos de los últimos 6 meses (incluido el actual, solo hasta hoy)
-- -----------------------------------------------------------------------------
DO $$
DECLARE
    nomina   uuid := '10000000-0000-4000-8000-000000000001';
    ahorro   uuid := '10000000-0000-4000-8000-000000000002';
    usd      uuid := '10000000-0000-4000-8000-000000000003';
    banamex  uuid := '10000000-0000-4000-8000-000000000006';
    nu       uuid := '10000000-0000-4000-8000-000000000007';
    c_salario uuid := '30000000-0000-4000-8000-000000000001';
    c_freelance uuid := '30000000-0000-4000-8000-000000000002';
    c_intereses uuid := '30000000-0000-4000-8000-000000000003';
    c_super  uuid := '30000000-0000-4000-8000-000000000010';
    c_rest   uuid := '30000000-0000-4000-8000-000000000011';
    c_transp uuid := '30000000-0000-4000-8000-000000000012';
    c_serv   uuid := '30000000-0000-4000-8000-000000000013';
    c_entret uuid := '30000000-0000-4000-8000-000000000014';
    c_salud  uuid := '30000000-0000-4000-8000-000000000015';
    c_educ   uuid := '30000000-0000-4000-8000-000000000016';
    m int;
    k int;
    base date;
BEGIN
    FOR m IN REVERSE 5..0 LOOP
        base := (date_trunc('month', CURRENT_DATE) - make_interval(months => m))::date;

        -- Ingresos
        PERFORM pg_temp.tx(nomina, 'INCOME', 14250, pg_temp.day_in_month(base, 15), c_salario, 'Nómina 1a quincena');
        PERFORM pg_temp.tx(nomina, 'INCOME', 14250, pg_temp.day_in_month(base, 31), c_salario, 'Nómina 2a quincena');
        PERFORM pg_temp.tx(ahorro, 'INCOME', 380 + m * 7, pg_temp.day_in_month(base, 1), c_intereses, 'Rendimientos');
        IF m IN (4, 2) THEN
            PERFORM pg_temp.tx(nomina, 'INCOME', 6000 + m * 250, pg_temp.day_in_month(base, 20), c_freelance, 'Proyecto freelance');
        END IF;

        -- Gastos con débito
        FOR k IN 0..3 LOOP
            PERFORM pg_temp.tx(nomina, 'EXPENSE', 1150 + ((m * 37 + k * 53) % 600), pg_temp.day_in_month(base, 3 + k * 7), c_super, 'Despensa semanal');
            PERFORM pg_temp.tx(nomina, 'EXPENSE', 160 + ((m * 41 + k * 29) % 190), pg_temp.day_in_month(base, 5 + k * 7), c_transp, 'Uber');
        END LOOP;
        PERFORM pg_temp.tx(nomina, 'EXPENSE', 520 + ((m * 61) % 300), pg_temp.day_in_month(base, 8), c_serv, 'Luz CFE');
        IF m = 3 THEN
            PERFORM pg_temp.tx(nomina, 'EXPENSE', 3200, pg_temp.day_in_month(base, 9), c_educ, 'Curso en línea');
        END IF;
        -- Movimiento SIN categoría (la categoría es opcional)
        PERFORM pg_temp.tx(nomina, 'EXPENSE', 250, pg_temp.day_in_month(base, 25), NULL, 'Retiro en cajero');

        -- Gastos en dólares
        PERFORM pg_temp.tx(usd, 'EXPENSE', 25 + m * 4, pg_temp.day_in_month(base, 18), c_entret, 'Steam');

        -- Compras con tarjeta Banamex
        PERFORM pg_temp.tx(banamex, 'CREDIT_CARD_PURCHASE', 890 + ((m * 73) % 700), pg_temp.day_in_month(base, 6), c_rest, NULL, 'La Docena');
        PERFORM pg_temp.tx(banamex, 'CREDIT_CARD_PURCHASE', 640 + ((m * 47) % 500), pg_temp.day_in_month(base, 20), c_rest, NULL, 'Sushi Itto');
        PERFORM pg_temp.tx(banamex, 'CREDIT_CARD_PURCHASE', 450, pg_temp.day_in_month(base, 13), c_entret, 'Boletos', 'Cinépolis');
        -- Compra después del corte (día 28 > corte 27): pertenece al ciclo SIGUIENTE
        PERFORM pg_temp.tx(banamex, 'CREDIT_CARD_PURCHASE', 1350, pg_temp.day_in_month(base, 28), c_super, NULL, 'Costco');

        -- Compras con tarjeta Nu
        PERFORM pg_temp.tx(nu, 'CREDIT_CARD_PURCHASE', 2050 + ((m * 31) % 400), pg_temp.day_in_month(base, 22), c_super, NULL, 'Walmart');
        PERFORM pg_temp.tx(nu, 'CREDIT_CARD_PURCHASE', 380, pg_temp.day_in_month(base, 12), c_salud, NULL, 'Farmacia San Pablo');

        -- Transferencia mensual a ahorro
        PERFORM pg_temp.transfer(nomina, ahorro, 'TRANSFER', 5000, pg_temp.day_in_month(base, 16), 'Ahorro mensual');

        -- Pagos de tarjeta (desde la nómina). El del mes más viejo no existe: la tarjeta empezó ese mes.
        IF m < 5 THEN
            PERFORM pg_temp.transfer(nomina, banamex, 'CREDIT_CARD_PAYMENT', 4200, pg_temp.day_in_month(base, 5), 'Pago Banamex');
            PERFORM pg_temp.transfer(nomina, nu, 'CREDIT_CARD_PAYMENT', 3100, pg_temp.day_in_month(base, 10), 'Pago Nu');
        END IF;
    END LOOP;

    -- Un movimiento con fecha HOY (para probar "últimos movimientos" del dashboard).
    PERFORM pg_temp.tx(nomina, 'EXPENSE', 89.50, CURRENT_DATE, c_rest, 'Café');
    -- Gastos de HOY para que, sin importar el día del mes en que se siembre, haya
    -- presupuestos con alerta en el mes actual: Transporte siempre EXCEEDED
    -- (1,700 de 1,500) y Restaurantes al menos NEAR_LIMIT (739.50 de 800 a
    -- inicio de mes; EXCEEDED si ya pasaron los días 6 y 20).
    PERFORM pg_temp.tx(banamex, 'CREDIT_CARD_PURCHASE', 650, CURRENT_DATE, c_rest, 'Cena de cumpleaños', 'Pujol');
    PERFORM pg_temp.tx(nomina, 'EXPENSE', 1700, CURRENT_DATE, c_transp, 'Tarjeta de movilidad (recarga anual)');

    -- Beto: datos propios (Ana nunca debe verlos)
    PERFORM pg_temp.tx('10000000-0000-4000-8000-0000000000b1', 'INCOME', 18000, CURRENT_DATE - 20, '30000000-0000-4000-8000-0000000000b1', 'Sueldo');
    PERFORM pg_temp.tx('10000000-0000-4000-8000-0000000000b1', 'EXPENSE', 420, CURRENT_DATE - 3, '30000000-0000-4000-8000-0000000000b2', 'Tacos');
END
$$;

-- -----------------------------------------------------------------------------
-- Planes MSI / MCI (mismo cálculo que InstallmentPlanService.create)
-- -----------------------------------------------------------------------------
DO $$
DECLARE
    p record;
    card record;
    purchase_id uuid;
    interest numeric;
    total numeric;
    regular numeric;
    last_amount numeric;
    first_due date;
    n int;
BEGIN
    FOR p IN
        SELECT * FROM (VALUES
            -- id del plan,                          tarjeta,                                monto,  fecha compra,         comercio,        cuotas, tasa % mensual, categoría
            ('50000000-0000-4000-8000-000000000001'::uuid, '20000000-0000-4000-8000-000000000001'::uuid, 18000::numeric, CURRENT_DATE - 100, 'Liverpool',     12, 0::numeric,   '30000000-0000-4000-8000-000000000016'::uuid),
            ('50000000-0000-4000-8000-000000000002'::uuid, '20000000-0000-4000-8000-000000000002'::uuid,  6000::numeric, CURRENT_DATE - 40,  'Mercado Libre',  6, 1.5::numeric, '30000000-0000-4000-8000-000000000010'::uuid),
            ('50000000-0000-4000-8000-000000000003'::uuid, '20000000-0000-4000-8000-000000000001'::uuid,  2400::numeric, CURRENT_DATE - 170, 'Sanborns',       3, 0::numeric,   '30000000-0000-4000-8000-000000000014'::uuid)
        ) AS t(id, card_id, amount, purchase_date, merchant, installments, rate, category_id)
    LOOP
        SELECT cc.*, a.id AS acc_id INTO card
          FROM credit_cards cc JOIN accounts a ON a.id = cc.account_id WHERE cc.id = p.card_id;

        interest := round(p.amount * p.rate / 100 * p.installments, 4);
        total := p.amount + interest;
        regular := trunc(total / p.installments, 4);  -- RoundingMode.DOWN
        last_amount := total - regular * (p.installments - 1);
        first_due := pg_temp.payment_due(pg_temp.closing_on_or_after(card.closing_day, p.purchase_date), card.closing_day, card.payment_due_day);

        purchase_id := pg_temp.tx(card.acc_id, 'CREDIT_CARD_PURCHASE', total, p.purchase_date, p.category_id,
                                  'Compra a ' || p.installments || (CASE WHEN p.rate = 0 THEN ' MSI' ELSE ' MCI' END), p.merchant);

        INSERT INTO installment_plans (id, credit_card_id, transaction_id, plan_type, original_amount, installment_count,
                                       interest_rate, interest_amount, total_amount, installment_amount, start_date, end_date,
                                       status, created_at, updated_at)
        VALUES (p.id, p.card_id, purchase_id, CASE WHEN p.rate = 0 THEN 'MSI' ELSE 'MCI' END, p.amount, p.installments,
                p.rate, interest, total, regular, p.purchase_date, (first_due + make_interval(months => p.installments - 1))::date,
                'ACTIVE', p.purchase_date + time '12:00', p.purchase_date + time '12:00');

        FOR n IN 1..p.installments LOOP
            INSERT INTO installments (id, installment_plan_id, number, due_date, amount, status, created_at, updated_at)
            VALUES (gen_random_uuid(), p.id, n, (first_due + make_interval(months => n - 1))::date,
                    CASE WHEN n = p.installments THEN last_amount ELSE regular END, 'PENDING',
                    p.purchase_date + time '12:00', p.purchase_date + time '12:00');
        END LOOP;
    END LOOP;
END
$$;

-- Un pago de tarjeta marca como pagadas las cuotas con vencimiento <= fin del mes
-- del pago (InstallmentPlanService.markDueInstallmentsAsPaidByPayment).
UPDATE installments i
   SET status = 'PAID', paid_at = pay.last_payment + time '09:00', updated_at = now()
  FROM installment_plans ip
  JOIN credit_cards cc ON cc.id = ip.credit_card_id
  JOIN LATERAL (
      SELECT max(t.date) AS last_payment
        FROM transactions t
       WHERE t.account_id = cc.account_id AND t.type = 'CREDIT_CARD_PAYMENT'
         AND t.date >= ip.start_date
  ) pay ON true
 WHERE i.installment_plan_id = ip.id
   AND pay.last_payment IS NOT NULL
   AND i.due_date <= (date_trunc('month', pay.last_payment) + interval '1 month - 1 day')::date;

UPDATE installment_plans ip SET status = 'COMPLETED', updated_at = now()
 WHERE NOT EXISTS (SELECT 1 FROM installments i WHERE i.installment_plan_id = ip.id AND i.status = 'PENDING');

-- -----------------------------------------------------------------------------
-- Cargos programados
-- -----------------------------------------------------------------------------
INSERT INTO scheduled_charges (id, user_id, account_id, name, amount, category_id, description, frequency,
                               day_of_month, month_of_year, start_date, end_date, status, created_at, updated_at) VALUES
    -- Mensual a tarjeta → genera CREDIT_CARD_PURCHASE
    ('40000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000006',
     'Netflix', 299, '30000000-0000-4000-8000-000000000014', NULL, 'MONTHLY', 15, NULL,
     (date_trunc('month', CURRENT_DATE) - interval '5 months')::date, NULL, 'ACTIVE', now() - interval '160 days', now() - interval '160 days'),
    -- Mensual a débito → genera EXPENSE
    ('40000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000001',
     'Internet Telmex', 599, '30000000-0000-4000-8000-000000000013', 'Infinitum 200 Mbps', 'MONTHLY', 10, NULL,
     (date_trunc('month', CURRENT_DATE) - interval '5 months')::date, NULL, 'ACTIVE', now() - interval '160 days', now() - interval '160 days'),
    -- Anual
    ('40000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000007',
     'Amazon Prime', 899, '30000000-0000-4000-8000-000000000014', NULL, 'YEARLY', 20,
     extract(month FROM CURRENT_DATE - 60)::int,
     CURRENT_DATE - 90, NULL, 'ACTIVE', now() - interval '90 days', now() - interval '90 days'),
    -- Día 31: en meses cortos cae el último día. Se pausará más abajo.
    ('40000000-0000-4000-8000-000000000004', 'a0000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000001',
     'Gimnasio Smart Fit', 549, '30000000-0000-4000-8000-000000000015', NULL, 'MONTHLY', 31, NULL,
     (date_trunc('month', CURRENT_DATE) - interval '5 months')::date, NULL, 'ACTIVE', now() - interval '160 days', now() - interval '160 days'),
    -- Con fecha de fin ya pasada → terminará como FINISHED
    ('40000000-0000-4000-8000-000000000005', 'a0000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000006',
     'Spotify (promo 3 meses)', 129, '30000000-0000-4000-8000-000000000014', NULL, 'MONTHLY', 2, NULL,
     (date_trunc('month', CURRENT_DATE) - interval '5 months')::date,
     (date_trunc('month', CURRENT_DATE) - interval '3 months')::date + 5, 'ACTIVE', now() - interval '160 days', now() - interval '160 days'),
    -- Cancelado (baja lógica): nunca generó nada
    ('40000000-0000-4000-8000-000000000006', 'a0000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000001',
     'Revista digital', 99, '30000000-0000-4000-8000-000000000016', NULL, 'MONTHLY', 1, NULL,
     CURRENT_DATE + 10, NULL, 'ACTIVE', now() - interval '30 days', now() - interval '30 days');

UPDATE scheduled_charges
   SET next_run_date = pg_temp.sched_first(frequency, day_of_month, month_of_year, start_date);

SELECT pg_temp.run_charge('40000000-0000-4000-8000-000000000001', CURRENT_DATE);
SELECT pg_temp.run_charge('40000000-0000-4000-8000-000000000002', CURRENT_DATE);
SELECT pg_temp.run_charge('40000000-0000-4000-8000-000000000003', CURRENT_DATE);
SELECT pg_temp.run_charge('40000000-0000-4000-8000-000000000004', CURRENT_DATE - 60);
SELECT pg_temp.run_charge('40000000-0000-4000-8000-000000000005', CURRENT_DATE);

UPDATE scheduled_charges SET status = 'PAUSED'
 WHERE id = '40000000-0000-4000-8000-000000000004';
UPDATE scheduled_charges SET status = 'CANCELLED', next_run_date = NULL
 WHERE id = '40000000-0000-4000-8000-000000000006';

-- -----------------------------------------------------------------------------
-- Saldos: apertura + efecto de todos los movimientos (siempre cuadra con el ledger)
-- -----------------------------------------------------------------------------
UPDATE accounts a
   SET balance = a.balance + coalesce((SELECT sum(t.balance_effect) FROM transactions t WHERE t.account_id = a.id), 0);

-- -----------------------------------------------------------------------------
-- Presupuestos (Ana): general + por categoría. El estado (OK / NEAR_LIMIT /
-- EXCEEDED) NO se guarda: se calcula al consultar con el gasto del mes.
-- -----------------------------------------------------------------------------
INSERT INTO budgets (id, user_id, category_id, amount, created_at, updated_at) VALUES
    ('60000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', NULL,                                    25000, now() - interval '90 days', now() - interval '90 days'),
    ('60000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000000010',   7000, now() - interval '90 days', now() - interval '90 days'),
    ('60000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000000011',    800, now() - interval '90 days', now() - interval '90 days'),
    ('60000000-0000-4000-8000-000000000004', 'a0000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000000012',   1500, now() - interval '90 days', now() - interval '90 days');

-- -----------------------------------------------------------------------------
-- Notificaciones de ejemplo (la app genera más al vuelo en GET /notifications)
-- -----------------------------------------------------------------------------
INSERT INTO notifications (id, user_id, type, title, message, related_entity_id, for_date, status, read_at, created_at, updated_at) VALUES
    (gen_random_uuid(), 'a0000000-0000-4000-8000-000000000001', 'SCHEDULED_CHARGE_POSTED', 'Cargo programado registrado',
     'Se registró el cargo de Netflix por $299.00 en Banamex Oro.', '40000000-0000-4000-8000-000000000001',
     CURRENT_DATE - 20, 'READ', now() - interval '19 days', now() - interval '20 days', now() - interval '19 days'),
    (gen_random_uuid(), 'a0000000-0000-4000-8000-000000000001', 'SCHEDULED_CHARGE_FAILED', 'Cargo programado pausado',
     'No se pudo registrar el cargo de Gimnasio Smart Fit: revísalo y reanúdalo.', '40000000-0000-4000-8000-000000000004',
     CURRENT_DATE - 55, 'UNREAD', NULL, now() - interval '55 days', now() - interval '55 days'),
    (gen_random_uuid(), 'a0000000-0000-4000-8000-000000000001', 'SAT_SYNC_COMPLETED', 'Sincronización con el SAT',
     'Se descargaron 3 facturas nuevas.', NULL,
     CURRENT_DATE - 2, 'UNREAD', NULL, now() - interval '2 days', now() - interval '2 days');

-- -----------------------------------------------------------------------------
-- Auditoría: una fila por operación de negocio (una por transferencia/pago,
-- no una por pierna), igual que AuditLogService.
-- -----------------------------------------------------------------------------
INSERT INTO audit_log (id, user_id, event_type, entity_type, entity_id, summary, occurred_at)
SELECT gen_random_uuid(), a.user_id,
       CASE t.type
           WHEN 'CREDIT_CARD_PURCHASE' THEN 'CREDIT_CARD_PURCHASE_CREATED'
           WHEN 'CREDIT_CARD_PAYMENT'  THEN 'PAYMENT_CREATED'
           ELSE 'TRANSACTION_CREATED'
       END,
       'Transaction', t.id,
       CASE t.type
           WHEN 'INCOME'               THEN 'Ingreso de $' || to_char(t.amount, 'FM999999990.00') || ' en ''' || a.name || '''.'
           WHEN 'EXPENSE'              THEN 'Gasto de $' || to_char(t.amount, 'FM999999990.00') || ' en ''' || a.name || '''.'
           WHEN 'CREDIT_CARD_PURCHASE' THEN 'Compra de $' || to_char(t.amount, 'FM999999990.00') || ' en ''' || coalesce(t.merchant, '') || ''' con ''' || a.name || '''.'
           WHEN 'CREDIT_CARD_PAYMENT'  THEN 'Pago de $' || to_char(t.amount, 'FM999999990.00') || ' a ''' || ca.name || ''' desde ''' || a.name || '''.'
           ELSE 'Transferencia de $' || to_char(t.amount, 'FM999999990.00') || ' de ''' || a.name || ''' a ''' || ca.name || '''.'
       END,
       t.created_at
  FROM transactions t
  JOIN accounts a ON a.id = t.account_id
  LEFT JOIN accounts ca ON ca.id = t.counter_account_id
 WHERE t.transfer_group_id IS NULL OR t.balance_effect < 0;

INSERT INTO audit_log (id, user_id, event_type, entity_type, entity_id, summary, occurred_at)
SELECT gen_random_uuid(), 'a0000000-0000-4000-8000-000000000001', 'INSTALLMENT_PLAN_CREATED', 'InstallmentPlan', ip.id,
       'Plan ' || ip.plan_type || ' de $' || to_char(ip.total_amount, 'FM999999990.00') || ' a ' || ip.installment_count || ' cuotas.',
       ip.created_at
  FROM installment_plans ip;

-- -----------------------------------------------------------------------------
-- SAT (módulo avanzado). Se usan los RFC PÚBLICOS DE PRUEBA del SAT
-- (EKU9003173C9 / XOJI740919U48), no datos reales. No se siembra ninguna
-- e.firma (sat_certificate): la tarea de ese módulo genera una de prueba.
-- -----------------------------------------------------------------------------
INSERT INTO sat_contraparte_rfc (id, user_id, rfc, alias, created_at, updated_at) VALUES
    ('70000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'EKU9003173C9', 'Escuela Kemper (RFC de pruebas SAT)', now() - interval '30 days', now() - interval '30 days');

INSERT INTO cfdi_invoice (id, user_id, uuid_fiscal, tipo, rfc_emisor, nombre_emisor, rfc_receptor, nombre_receptor,
                          fecha_emision, subtotal, iva, total, moneda, forma_pago, metodo_pago, uso_cfdi, estado_sat,
                          xml_content, created_at, updated_at)
SELECT ('80000000-0000-4000-8000-00000000000' || n)::uuid,
       'a0000000-0000-4000-8000-000000000001',
       upper(uuid_fiscal), 'RECIBIDAS',
       'EKU9003173C9', 'ESCUELA KEMPER URGATE', 'XOJI740919U48', 'INGRID XODAR JIMENEZ',
       fecha, subtotal, round(subtotal * 0.16, 2), round(subtotal * 1.16, 2), 'MXN', '03', 'PUE', 'G03', estado,
       convert_to(
           '<?xml version="1.0" encoding="UTF-8"?>' ||
           '<cfdi:Comprobante xmlns:cfdi="http://www.sat.gob.mx/cfd/4" xmlns:tfd="http://www.sat.gob.mx/TimbreFiscalDigital" ' ||
           'Version="4.0" Fecha="' || to_char(fecha, 'YYYY-MM-DD"T"HH24:MI:SS') || '" SubTotal="' || subtotal || '" ' ||
           'Total="' || round(subtotal * 1.16, 2) || '" Moneda="MXN" FormaPago="03" MetodoPago="PUE" TipoDeComprobante="I" LugarExpedicion="26015">' ||
           '<cfdi:Emisor Rfc="EKU9003173C9" Nombre="ESCUELA KEMPER URGATE" RegimenFiscal="601"/>' ||
           '<cfdi:Receptor Rfc="XOJI740919U48" Nombre="INGRID XODAR JIMENEZ" UsoCFDI="G03" DomicilioFiscalReceptor="88965" RegimenFiscalReceptor="605"/>' ||
           '<cfdi:Conceptos><cfdi:Concepto ClaveProdServ="86121500" Cantidad="1" ClaveUnidad="E48" Descripcion="' || concepto || '" ValorUnitario="' || subtotal || '" Importe="' || subtotal || '" ObjetoImp="02"/></cfdi:Conceptos>' ||
           '<cfdi:Impuestos TotalImpuestosTrasladados="' || round(subtotal * 0.16, 2) || '"><cfdi:Traslados><cfdi:Traslado Base="' || subtotal || '" Impuesto="002" TipoFactor="Tasa" TasaOCuota="0.160000" Importe="' || round(subtotal * 0.16, 2) || '"/></cfdi:Traslados></cfdi:Impuestos>' ||
           '<cfdi:Complemento><tfd:TimbreFiscalDigital Version="1.1" UUID="' || upper(uuid_fiscal) || '" FechaTimbrado="' || to_char(fecha, 'YYYY-MM-DD"T"HH24:MI:SS') || '"/></cfdi:Complemento>' ||
           '</cfdi:Comprobante>', 'UTF8'),
       now() - interval '2 days', now() - interval '2 days'
  FROM (VALUES
      (1, 'a1b2c3d4-0001-4000-8000-0000000000f1', (CURRENT_DATE - 50) + time '10:15', 2500.00::numeric, 'Colegiatura',     'VIGENTE'),
      (2, 'a1b2c3d4-0002-4000-8000-0000000000f2', (CURRENT_DATE - 20) + time '11:30', 2500.00::numeric, 'Colegiatura',     'VIGENTE'),
      (3, 'a1b2c3d4-0003-4000-8000-0000000000f3', (CURRENT_DATE - 5)  + time '09:00',  850.00::numeric, 'Material didáctico', 'CANCELADO')
  ) AS t(n, uuid_fiscal, fecha, subtotal, concepto, estado);
