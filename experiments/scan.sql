CREATE TABLE scan_demo AS SELECT i AS id, i % 100 AS status, repeat('x',100) AS payload FROM generate_series(1,1000000) i;
CREATE INDEX ON scan_demo(status);
ANALYZE scan_demo;
EXPLAIN (ANALYZE, BUFFERS) SELECT * FROM scan_demo WHERE status=1;
EXPLAIN (ANALYZE, BUFFERS) SELECT * FROM scan_demo WHERE status<90;
