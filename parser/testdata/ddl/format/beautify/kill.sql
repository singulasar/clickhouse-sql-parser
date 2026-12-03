-- Origin SQL:
KILL QUERY WHERE user = 'default';
KILL QUERY ON CLUSTER my_cluster WHERE query_id = 'abc' SYNC;
KILL QUERY WHERE user = 'default' TEST;
KILL MUTATION WHERE database = 'db' AND table = 't';
KILL TRANSACTION WHERE tid = (1, 1, 1);
KILL PART_MOVE_TO_SHARD WHERE part_name = 'all_0_0_0';


-- Beautify SQL:
KILL QUERY WHERE user = 'default';
KILL QUERY ON CLUSTER my_cluster WHERE query_id = 'abc' SYNC;
KILL QUERY WHERE user = 'default' TEST;
KILL MUTATION WHERE database = 'db'
AND
  table = 't';
KILL TRANSACTION WHERE tid = (1, 1, 1);
KILL PART_MOVE_TO_SHARD WHERE part_name = 'all_0_0_0';
