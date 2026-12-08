-- Origin SQL:
BACKUP TABLE db.t AS db.u TO File('backup.zip');
BACKUP TABLE t, TABLE u TO Disk('backups', 'b.zip');
BACKUP TEMPORARY TABLE t, VIEW v, DICTIONARY d TO Null;
BACKUP TABLE t PARTITION 'p' TO Null;
BACKUP TABLE t PARTITIONS 1, 2 TO Null;
BACKUP DATABASE d AS e EXCEPT TABLES t, u TO Null;
BACKUP DATABASE d, TABLE t TO Null;
BACKUP ALL TO Null;
BACKUP ALL EXCEPT DATABASES d, e EXCEPT TABLES db.t, db.u TO Null;
BACKUP ALL EXCEPT DATABASE d EXCEPT TABLE db.t TO Null;
BACKUP TABLE t ON CLUSTER my_cluster TO S3('https://host/bucket/path', 'key', 'secret');
BACKUP TABLE t TO Null SETTINGS async = 1, base_backup = Disk('backups', 'base.zip');
BACKUP TABLE t TO Null ASYNC;
BACKUP TABLE t TO Null SETTINGS compression_level = 3 SYNC;
BACKUP TABLE t TO backup_destination;
RESTORE TABLE t AS u FROM Disk('backups', 'b.zip');
RESTORE DATABASE d AS e FROM File('backup.zip') SETTINGS allow_non_empty_tables = 1;
RESTORE ALL EXCEPT DATABASES d FROM Null ASYNC;
BACKUP DATABASE d EXCEPT TABLES d.t TO Null;


-- Beautify SQL:
BACKUP TABLE db.t AS db.u TO File('backup.zip');
BACKUP TABLE t, TABLE u TO Disk('backups', 'b.zip');
BACKUP TEMPORARY TABLE t, VIEW v, DICTIONARY d TO Null;
BACKUP TABLE t PARTITIONS 'p' TO Null;
BACKUP TABLE t PARTITIONS 1, 2 TO Null;
BACKUP DATABASE d AS e EXCEPT TABLES t, u TO Null;
BACKUP DATABASE d, TABLE t TO Null;
BACKUP ALL TO Null;
BACKUP ALL EXCEPT DATABASES d, e EXCEPT TABLES db.t, db.u TO Null;
BACKUP ALL EXCEPT DATABASES d EXCEPT TABLES db.t TO Null;
BACKUP TABLE t ON CLUSTER my_cluster TO S3('https://host/bucket/path', 'key', 'secret');
BACKUP TABLE t TO Null SETTINGS
  async=1,
  base_backup=Disk('backups', 'base.zip');
BACKUP TABLE t TO Null ASYNC;
BACKUP TABLE t TO Null SETTINGS
  compression_level=3 SYNC;
BACKUP TABLE t TO backup_destination;
RESTORE TABLE t AS u FROM Disk('backups', 'b.zip');
RESTORE DATABASE d AS e FROM File('backup.zip') SETTINGS
  allow_non_empty_tables=1;
RESTORE ALL EXCEPT DATABASES d FROM Null ASYNC;
BACKUP DATABASE d EXCEPT TABLES d.t TO Null;
