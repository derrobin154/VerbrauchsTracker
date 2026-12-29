-- What a meter costs. Mode price only uses unit_price, mode budget also the
-- base fee per month and the advance payments of a billing year.
ALTER TABLE meters
    ADD COLUMN cost_mode         text           NOT NULL DEFAULT 'none' CHECK (cost_mode IN ('none', 'price', 'budget')),
    ADD COLUMN unit_price        numeric(14, 6) NOT NULL DEFAULT 0 CHECK (unit_price >= 0),
    ADD COLUMN base_fee          numeric(12, 2) NOT NULL DEFAULT 0 CHECK (base_fee >= 0),
    ADD COLUMN payment           numeric(12, 2) NOT NULL DEFAULT 0 CHECK (payment >= 0),
    ADD COLUMN payments_per_year int            NOT NULL DEFAULT 12 CHECK (payments_per_year BETWEEN 1 AND 12),
    -- Any first day of a billing year, only its day and month matter.
    ADD COLUMN billing_start     date;
