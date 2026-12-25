-- One-minute candles of 41 days, 2026-01-01 to 2026-02-10 (UTC). The price is a daily wave on top of a two-week wave,
-- both made of straight lines, so that every figure is an exact decimal. A shift moves one symbol against another.

CREATE TEMPORARY TABLE symbols (symbol text, shift integer);
INSERT INTO symbols VALUES ('ALPHAUSDT', 0), ('BETAUSDT', 5040);

CREATE TEMPORARY TABLE waves AS
SELECT symbol,
       timestamptz '2026-01-01 00:00:00+00' + minute * interval '1 minute' AS open_time,
       round(100 + abs((minute + shift) % 1440 - 720) / 72.0 + abs((minute + shift) % 20160 - 10080) / 504.0, 2) AS open,
       round(100 + abs((minute + shift + 1) % 1440 - 720) / 72.0 + abs((minute + shift + 1) % 20160 - 10080) / 504.0, 2) AS close,
       (100 + minute % 60)::numeric AS volume
FROM symbols, generate_series(0, 41 * 1440 - 1) AS minute;

INSERT INTO "TradingSymbols" (symbol, market, is_watched, display_name, registered_at)
SELECT symbol, 'crypto', false, symbol, timestamptz '2026-01-01 00:00:00+00' FROM symbols;

INSERT INTO "KCandles" (symbol, open_time, open, high, low, close, volume, quote_volume, taker_buy_base_volume, taker_buy_quote_volume)
SELECT symbol, open_time, open, greatest(open, close) + 0.05, least(open, close) - 0.05, close,
       volume, volume * open, volume / 2, volume * open / 2
FROM waves;

INSERT INTO "ContractTradingSymbols" (symbol, is_watched, tick_size, quantity_step, minimum_quantity, minimum_notional,
                                      maintenance_margin_rate, liquidation_fee_rate, funding_interval_hours, specification_updated_at)
VALUES ('ALPHAUSDT', true, 0.01, 0.001, 0.001, 5, 0.004, 0.0125, 8, timestamptz '2026-01-01 00:00:00+00');

INSERT INTO "KCandleContracts" (symbol, open_time, open, high, low, close, volume, quote_volume, taker_buy_base_volume,
                                taker_buy_quote_volume, trade_count, mark_open, mark_high, mark_low, mark_close,
                                index_open, index_high, index_low, index_close,
                                premium_index_open, premium_index_high, premium_index_low, premium_index_close)
SELECT symbol, open_time, open, greatest(open, close) + 0.05, least(open, close) - 0.05, close,
       volume, volume * open, volume / 2, volume * open / 2, 25, open, greatest(open, close) + 0.04, least(open, close) - 0.04, close,
       open, greatest(open, close) + 0.03, least(open, close) - 0.03, close, 0.0001, 0.0002, -0.0001, 0.0001
FROM waves WHERE symbol = 'ALPHAUSDT';

INSERT INTO "ContractFundingRateSettlements" (symbol, settlement_time, funding_rate, mark_price)
SELECT 'ALPHAUSDT', settlement_time, CASE WHEN extract(hour FROM settlement_time AT TIME ZONE 'UTC') = 8 THEN -0.00005 ELSE 0.0001 END, 110
FROM generate_series(timestamptz '2026-01-01 00:00:00+00', timestamptz '2026-02-10 16:00:00+00', interval '8 hours') AS settlement_time;
