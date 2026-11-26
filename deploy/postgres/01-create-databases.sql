-- Run once, when the postgres data volume is first created
-- One databse per service: each service owns its data


CREATE DATABASE wallet;
CREATE DATABASE auth;
CREATE DATABASE transfer;