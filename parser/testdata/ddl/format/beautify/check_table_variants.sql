-- Origin SQL:
CHECK TABLE t;
CHECK TABLE db.t PARTITION '2026-01';
CHECK TABLE t PARTITION ID '202601';
CHECK TABLE t PART 'all_1_1_0';
CHECK TABLE t SETTINGS check_query_single_value_result = 0;
CHECK TABLE t PARTITION 'p' SETTINGS check_query_single_value_result = 0, max_threads = 2;
CHECK ALL TABLES;
CHECK ALL TABLES SETTINGS check_query_single_value_result = 0;
check all tables;
check table t part 'x';


-- Beautify SQL:
CHECK TABLE t;
CHECK TABLE db.t PARTITION '2026-01';
CHECK TABLE t PARTITION '202601';
CHECK TABLE t PART 'all_1_1_0';
CHECK TABLE t SETTINGS
  check_query_single_value_result=0;
CHECK TABLE t PARTITION 'p' SETTINGS
  check_query_single_value_result=0,
  max_threads=2;
CHECK ALL TABLES;
CHECK ALL TABLES SETTINGS
  check_query_single_value_result=0;
CHECK ALL TABLES;
CHECK TABLE t PART 'x';
