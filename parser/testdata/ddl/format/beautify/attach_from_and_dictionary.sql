-- Origin SQL:
ATTACH TABLE t FROM '/path/to/data';
ATTACH TABLE IF NOT EXISTS db.t UUID '61f0c404-5cb3-11e7-907b-a6006ad3dba0' FROM '/path/to/data' ON CLUSTER my_cluster;
ATTACH TABLE t FROM '/path/to/data' (a UInt8) ENGINE = Memory;
ATTACH DICTIONARY d;
ATTACH DICTIONARY IF NOT EXISTS db.d UUID '61f0c404-5cb3-11e7-907b-a6006ad3dba0' ON CLUSTER my_cluster;
attach dictionary d;


-- Beautify SQL:
ATTACH TABLE t FROM '/path/to/data';
ATTACH TABLE IF NOT EXISTS db.t UUID '61f0c404-5cb3-11e7-907b-a6006ad3dba0' FROM '/path/to/data' ON CLUSTER my_cluster;
ATTACH TABLE t FROM '/path/to/data'
(
  a UInt8
)
ENGINE = Memory;
ATTACH DICTIONARY d;
ATTACH DICTIONARY IF NOT EXISTS db.d
UUID '61f0c404-5cb3-11e7-907b-a6006ad3dba0'
ON CLUSTER my_cluster;
ATTACH DICTIONARY d;
