CREATE USER u IDENTIFIED BY 'secret' VALID UNTIL '2030-01-01' HOST ANY;
CREATE USER u HOST LOCAL, IP '10.0.0.1', NAME 'host.example.com';
CREATE USER u DEFAULT ROLE ALL EXCEPT r1, r2;
CREATE USER u DEFAULT ROLE r1, r2 EXCEPT r3;
CREATE USER u IN 'local_directory' HOST ANY;
CREATE USER u HOST ANY IN local_directory SETTINGS max_threads = 1;
create user u default role r1 default database d;
