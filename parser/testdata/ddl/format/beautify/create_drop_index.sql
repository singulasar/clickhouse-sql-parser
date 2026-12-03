-- Origin SQL:
CREATE INDEX i ON t (a) TYPE minmax GRANULARITY 1;
CREATE INDEX IF NOT EXISTS i ON db.t ON CLUSTER my_cluster (a, b) TYPE set(10) GRANULARITY 3;
CREATE INDEX i ON t a + 1 TYPE minmax;
CREATE INDEX i ON t (a) TYPE bloom_filter(0.01) GRANULARITY 4;
CREATE INDEX i ON t (a);
CREATE INDEX i ON t (a) GRANULARITY 2;
CREATE UNIQUE INDEX i ON t (a) TYPE minmax;
DROP INDEX i ON t;
DROP INDEX IF EXISTS i ON db.t ON CLUSTER my_cluster;
create index i on t (a) type minmax granularity 1;
drop index i on t;


-- Beautify SQL:
CREATE INDEX i ON t (a) TYPE minmax GRANULARITY 1;
CREATE INDEX IF NOT EXISTS i ON db.t ON CLUSTER my_cluster (a, b) TYPE set(10) GRANULARITY 3;
CREATE INDEX i ON t a + 1 TYPE minmax;
CREATE INDEX i ON t (a) TYPE bloom_filter(0.01) GRANULARITY 4;
CREATE INDEX i ON t (a);
CREATE INDEX i ON t (a) GRANULARITY 2;
CREATE UNIQUE INDEX i ON t (a) TYPE minmax;
DROP INDEX i ON t;
DROP INDEX IF EXISTS i ON db.t ON CLUSTER my_cluster;
CREATE INDEX i ON t (a) TYPE minmax GRANULARITY 1;
DROP INDEX i ON t;
