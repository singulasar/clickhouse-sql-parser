-- Origin SQL:
CREATE TABLE t (a UInt8 PRIMARY KEY, b String DEFAULT 'x' PRIMARY KEY) ENGINE = MergeTree ORDER BY a;
CREATE TABLE t (a UInt8, b UInt8, PRIMARY KEY (a, b)) ENGINE = MergeTree ORDER BY (a, b);
CREATE TABLE t (PRIMARY KEY a, a UInt8) ENGINE = MergeTree ORDER BY a;
CREATE TABLE t (a UInt8 STATISTICS(tdigest, uniq)) ENGINE = MergeTree ORDER BY a;
CREATE TABLE t (a UInt8 COMMENT 'c' CODEC(ZSTD) STATISTICS(tdigest(1)) PRIMARY KEY, b UInt8) ENGINE = MergeTree ORDER BY a;
CREATE TABLE t (a UInt8 PRIMARY KEY COMMENT 'c', b UInt8) ENGINE = MergeTree ORDER BY a;
CREATE TABLE t (a UInt8 EPHEMERAL, b UInt8 DEFAULT a) ENGINE = Memory;
CREATE TABLE t (a UInt8 EPHEMERAL 1 + 1, b UInt8 DEFAULT a) ENGINE = Memory;
CREATE TABLE t (a EPHEMERAL 1, b UInt8) ENGINE = Memory;
CREATE TABLE t (a UInt8 EPHEMERAL COMMENT 'c', b UInt8) ENGINE = Memory;
create table t (a UInt8 primary key, b UInt8 statistics(tdigest)) engine = MergeTree order by a;


-- Beautify SQL:
CREATE TABLE t
(
  a UInt8 PRIMARY KEY,
  b String DEFAULT 'x' PRIMARY KEY
)
ENGINE = MergeTree
ORDER BY
  a;
CREATE TABLE t
(
  a UInt8,
  b UInt8,
  PRIMARY KEY (a, b)
)
ENGINE = MergeTree
ORDER BY
  (a, b);
CREATE TABLE t
(
  PRIMARY KEY a,
  a UInt8
)
ENGINE = MergeTree
ORDER BY
  a;
CREATE TABLE t
(
  a UInt8 STATISTICS(tdigest, uniq)
)
ENGINE = MergeTree
ORDER BY
  a;
CREATE TABLE t
(
  a UInt8 COMMENT 'c' CODEC(ZSTD) STATISTICS(tdigest(1)) PRIMARY KEY,
  b UInt8
)
ENGINE = MergeTree
ORDER BY
  a;
CREATE TABLE t
(
  a UInt8 COMMENT 'c' PRIMARY KEY,
  b UInt8
)
ENGINE = MergeTree
ORDER BY
  a;
CREATE TABLE t
(
  a UInt8 EPHEMERAL,
  b UInt8 DEFAULT a
)
ENGINE = Memory;
CREATE TABLE t
(
  a UInt8 EPHEMERAL 1 + 1,
  b UInt8 DEFAULT a
)
ENGINE = Memory;
CREATE TABLE t
(
  a EPHEMERAL 1,
  b UInt8
)
ENGINE = Memory;
CREATE TABLE t
(
  a UInt8 EPHEMERAL COMMENT 'c',
  b UInt8
)
ENGINE = Memory;
CREATE TABLE t
(
  a UInt8 PRIMARY KEY,
  b UInt8 STATISTICS(tdigest)
)
ENGINE = MergeTree
ORDER BY
  a;
