// Copyright 2017, The Meatpistol Authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package db

var Schema = `
SET time zone 'utc';

CREATE TABLE operations (
    operation_id    uuid PRIMARY KEY,
    operation_name  text UNIQUE,
    operation_desc  text,
    started_at      timestamptz,
    stopped_at      timestamptz
);
CREATE INDEX operation_name_idx ON operations(operation_name);

CREATE TABLE clients (
    client_id       uuid PRIMARY KEY,
    client_name     text UNIQUE,
    client_type     int,
    client_cert     text UNIQUE,
    created_at      timestamptz,
    updated_at      timestamptz,
    revoked_at      timestamptz,
    operation_id    uuid, -- REFERENCES operations(operation_id),
    last_upn        text,
    last_reason     text
);
CREATE INDEX client_name_idx ON clients(client_name);
CREATE INDEX client_type_idx ON clients(client_type);

CREATE TABLE sessions (
    session_id      uuid PRIMARY KEY, 
    client_id       uuid REFERENCES clients(client_id),
    sock_ip         text,
    sock_port       text,
    user_name       text,
    host_name       text,
    version         text,
    started_at      timestamptz,
    updated_at      timestamptz,
    stopped_at      timestamptz,
    stop_reason     text
);
CREATE INDEX session_client_idx ON sessions(client_id);

CREATE TABLE collections (
	collection_id 	uuid PRIMARY KEY,
	collection_name text UNIQUE,
    started_at      timestamptz,
    updated_at      timestamptz,
    stopped_at      timestamptz,
	channels        json,
    session_id      uuid, -- REFERENCES sessions(session_id),
    operation_id    uuid -- REFERENCES operations(operation_id)
);
CREATE INDEX collection_name_idx ON collections(collection_name);

CREATE TABLE channels (
	channel_id      uuid PRIMARY KEY,
	channel_name    text,
	channel_type    text,
	channel_mode    int,
	channel_size    bigint,
    channel_cap     bigint,
    started_at      timestamptz,
    updated_at      timestamptz,
    stopped_at      timestamptz,
    client_src      uuid, -- REFERENCES clients(client_id),
    client_dst      uuid, -- REFERENCES clients(client_id),
	collection_id   uuid REFERENCES collections(collection_id)
);

CREATE TABLE channel_events ( 
    channel_event_id     uuid PRIMARY KEY, -- bigserial PRIMARY KEY,
    channel_event_off    bigint,
    channel_event_len    int,
    channel_event_action int,
    channel_event_ts     timestamptz,
    channel_id           uuid REFERENCES channels(channel_id),
    session_id           uuid -- REFERENCES sessions(session_id)
);

CREATE TABLE blueprints (
    blueprint_id    uuid PRIMARY KEY,
    blueprint_name  text,
    blueprint_desc  text,
    blueprint_opt   json,
    core            text,
    modules         json, -- work out how to make this an array
    created_at      timestamptz,
    updated_at      timestamptz,
    client_id       uuid REFERENCES clients(client_id)
);
CREATE INDEX blueprint_name_idx ON blueprints(blueprint_name);

CREATE TABLE builds (
    build_id        uuid PRIMARY KEY,
    build_name      text UNIQUE,
    build_hash      text,
    build_log       text,
    build_opt       json,
    started_at      timestamptz,
    stopped_at      timestamptz,
    session_id      uuid REFERENCES sessions(session_id),
    operation_id    uuid REFERENCES operations(operation_id),
    blueprint_id    uuid REFERENCES blueprints(blueprint_id)
);
CREATE INDEX build_blueprint_idx ON builds(blueprint_id);

CREATE TABLE operators (
    operator_id     uuid PRIMARY KEY REFERENCES clients(client_id),
    operator_name   text UNIQUE, -- edge case fix for sql code gen
    blueprint_id    uuid, -- REFERENCES blueprints(blueprint_id),
    implant_id      uuid  -- REFERENCES clients(client_id)
);

CREATE TABLE implants (
    implant_id      uuid PRIMARY KEY REFERENCES clients(client_id),
    implant_name    text UNIQUE, -- edge case fix for sql code gen
    build_id        uuid -- REFERENCES builds(build_id)
);

CREATE TABLE events (
    event_id        bigserial PRIMARY KEY,
    event_type      int,
    event_desc      text,
    event_meta      json,
    event_ts        timestamptz
);

CREATE FUNCTION now_utc() RETURNS timestamp as $$
  SELECT now() at time zone 'utc'
$$ language sql;

CREATE FUNCTION null_time() RETURNS timestamp as $$
  SELECT '0001-01-01 00:00:00+00' at time zone 'utc'
$$ language sql;

CREATE FUNCTION null_uuid() RETURNS uuid as $$
  SELECT '00000000-0000-0000-0000-000000000000'::uuid
$$ language sql;
`
