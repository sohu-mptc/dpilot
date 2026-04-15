CREATE DATABASE dpilot;
CREATE TABLE IF NOT EXISTS "public"."job"
(
    "id"            uuid NOT NULL,
    "owner"         varchar,
    "name"          varchar,
    "func_name"     varchar,
    "input_table"   varchar,
    "input_column"  varchar,
    "filter"        varchar,
    "output_table"  varchar,
    "output_column" varchar,
    "raw_sql"       varchar,
    "app_id"        varchar,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "public"."execute_record"
(
    "job_id"  uuid NOT NULL,
    "last_id" int8,
    PRIMARY KEY ("job_id")
);
CREATE TABLE IF NOT EXISTS "public"."dify_func"
(
    "name" varchar,
    "app_id" varchar,
    "created_time" timestamp default current_timestamp,
    primary key ("name")
);