CREATE TABLE "users" (
    "id" bigserial,
    "user_id" varchar(100) NOT NULL,
    "role" smallint DEFAULT 0,
    "avatar" varchar(100),
    "nickname" varchar(100) NOT NULL,
    "password" varchar(100) NOT NULL,
    "email" varchar(100) NOT NULL,
    "description" text,
    "school" varchar(100),
    "major" varchar(100),
    "status" smallint DEFAULT 1,
    "search_vector" tsvector generated always as (to_tsvector('chinese', nickname)) stored,
    "created_at" timestamptz,
    "updated_at" timestamptz,
    PRIMARY KEY ("id")
);

create index idx_users_search_vector on users using GIN (search_vector);
CREATE INDEX IF NOT EXISTS "idx_users_nickname" ON "users" ("nickname");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_users_email" ON "users" ("email");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_users_user_id" ON "users" ("user_id");