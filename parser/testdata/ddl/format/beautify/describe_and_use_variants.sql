-- Origin SQL:
DESCRIBE TABLE t;
DESCRIBE db.t SETTINGS describe_include_subcolumns = 1;
DESC t;
DESCRIBE SELECT 1;
DESCRIBE (SELECT 1);
DESCRIBE TABLE (SELECT a FROM t WHERE a > 1);
DESCRIBE WITH 1 AS x SELECT x;
DESCRIBE SELECT 1 SETTINGS describe_include_subcolumns = 1;
DESCRIBE numbers(10);
DESCRIBE TABLE numbers(10) SETTINGS describe_extend_object_types = 1;
describe select 1;
USE d;
USE DATABASE d;
USE DATABASE `my db`;
use database d;
USE database;


-- Beautify SQL:
DESCRIBE TABLE t;
DESCRIBE db.t SETTINGS
  describe_include_subcolumns=1;
DESCRIBE t;
DESCRIBE SELECT
  1;
DESCRIBE (SELECT
  1);
DESCRIBE TABLE (SELECT
  a
FROM
  t
WHERE
  a > 1);
DESCRIBE WITH
  1 AS x
SELECT
  x;
DESCRIBE SELECT
  1
SETTINGS
  describe_include_subcolumns=1;
DESCRIBE numbers(10);
DESCRIBE TABLE numbers(10) SETTINGS
  describe_extend_object_types=1;
DESCRIBE SELECT
  1;
USE d;
USE DATABASE d;
USE DATABASE `my db`;
USE DATABASE d;
USE database;
