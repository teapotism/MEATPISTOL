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

package models

// AUTOMATICALLY GENERATED FILE. DO NOT EDIT.

var sql_generated = map[string]string{
    "blueprint_insert": `
        INSERT INTO blueprints (
            blueprint_id, blueprint_name, blueprint_desc, blueprint_opt, core,
            modules, created_at, updated_at, client_id
        ) VALUES (
            :blueprint_id, :blueprint_name, :blueprint_desc, :blueprint_opt, :core,
            :modules, :created_at, :updated_at, :client_id
        )
    `,
    "blueprint_update": `
        UPDATE blueprints
        SET blueprint_id = :blueprint_id,
            blueprint_name = :blueprint_name,
            blueprint_desc = :blueprint_desc,
            blueprint_opt = :blueprint_opt,
            core = :core,
            modules = :modules,
            created_at = :created_at,
            updated_at = :updated_at,
            client_id = :client_id
        WHERE blueprint_id = :blueprint_id
    `,
    "blueprint_by_id": `
    	SELECT * FROM blueprints WHERE blueprint_id = ?
    `,
    "blueprint_by_name": `
    	SELECT * FROM blueprints WHERE blueprint_name = ?
    `,
    "blueprints_by_limit": `
    	SELECT * FROM blueprints
    	ORDER BY updated_at DESC LIMIT ?
    `,
    "blueprint_names_by_limit": `
    	SELECT blueprint_name FROM blueprints
    	ORDER BY updated_at DESC LIMIT ?
    `,
    "blueprints_by_filter": `
    	SELECT * FROM blueprints
    	WHERE blueprint_name LIKE ? 
    	ORDER BY updated_at DESC LIMIT ?
    `,
    "build_insert": `
        INSERT INTO builds (
            build_id, build_name, build_hash, build_log, build_opt, started_at,
            stopped_at, session_id, operation_id, blueprint_id
        ) VALUES (
            :build_id, :build_name, :build_hash, :build_log, :build_opt,
            :started_at, :stopped_at, :session_id, :operation_id, :blueprint_id
        )
    `,
    "build_update": `
        UPDATE builds
        SET build_id = :build_id,
            build_name = :build_name,
            build_hash = :build_hash,
            build_log = :build_log,
            build_opt = :build_opt,
            started_at = :started_at,
            stopped_at = :stopped_at,
            session_id = :session_id,
            operation_id = :operation_id,
            blueprint_id = :blueprint_id
        WHERE build_id = :build_id
    `,
    "build_by_id": `
    	SELECT * FROM builds WHERE build_id = ?
    `,
    "build_by_name": `
    	SELECT * FROM builds WHERE build_name = ?
    `,
    "builds_by_limit": `
    	SELECT * FROM builds
    	ORDER BY started_at DESC LIMIT ?
    `,
    "build_names_by_limit": `
    	SELECT build_name FROM builds
    	ORDER BY started_at DESC LIMIT ?
    `,
    "builds_by_filter": `
    	SELECT * FROM builds
    	WHERE build_name LIKE ? 
    	ORDER BY started_at DESC LIMIT ?
    `,
    "collection_insert": `
        INSERT INTO collections (
            collection_id, collection_name, started_at, updated_at, stopped_at,
            channels, session_id, operation_id
        ) VALUES (
            :collection_id, :collection_name, :started_at, :updated_at, :stopped_at,
            :channels, :session_id, :operation_id
        )
    `,
    "collection_update": `
        UPDATE collections
        SET collection_id = :collection_id,
            collection_name = :collection_name,
            started_at = :started_at,
            updated_at = :updated_at,
            stopped_at = :stopped_at,
            channels = :channels,
            session_id = :session_id,
            operation_id = :operation_id
        WHERE collection_id = :collection_id
    `,
    "collection_by_id": `
    	SELECT * FROM collections WHERE collection_id = ?
    `,
    "collection_by_name": `
    	SELECT * FROM collections WHERE collection_name = ?
    `,
    "collections_by_limit": `
    	SELECT * FROM collections
    	ORDER BY updated_at DESC LIMIT ?
    `,
    "collection_names_by_limit": `
    	SELECT collection_name FROM collections
    	ORDER BY updated_at DESC LIMIT ?
    `,
    "collections_by_filter": `
    	SELECT * FROM collections
    	WHERE collection_name LIKE ? 
    	ORDER BY updated_at DESC LIMIT ?
    `,
    "channel_insert": `
        INSERT INTO channels (
            channel_id, channel_name, channel_type, channel_mode, channel_size,
            channel_cap, started_at, updated_at, stopped_at, client_src, client_dst,
            collection_id
        ) VALUES (
            :channel_id, :channel_name, :channel_type, :channel_mode, :channel_size,
            :channel_cap, :started_at, :updated_at, :stopped_at, :client_src,
            :client_dst, :collection_id
        )
    `,
    "channel_update": `
        UPDATE channels
        SET channel_id = :channel_id,
            channel_name = :channel_name,
            channel_type = :channel_type,
            channel_mode = :channel_mode,
            channel_size = :channel_size,
            channel_cap = :channel_cap,
            started_at = :started_at,
            updated_at = :updated_at,
            stopped_at = :stopped_at,
            client_src = :client_src,
            client_dst = :client_dst,
            collection_id = :collection_id
        WHERE channel_id = :channel_id
    `,
    "channel_by_id": `
    	SELECT * FROM channels WHERE channel_id = ?
    `,
    "channel_by_name": `
    	SELECT * FROM channels WHERE channel_name = ?
    `,
    "channels_by_limit": `
    	SELECT * FROM channels
    	ORDER BY updated_at DESC LIMIT ?
    `,
    "channel_names_by_limit": `
    	SELECT channel_name FROM channels
    	ORDER BY updated_at DESC LIMIT ?
    `,
    "channels_by_filter": `
    	SELECT * FROM channels
    	WHERE channel_name LIKE ? 
    	ORDER BY updated_at DESC LIMIT ?
    `,
    "channel_event_insert": `
        INSERT INTO channel_events (
            channel_event_id, channel_event_off, channel_event_len,
            channel_event_action, channel_event_ts, channel_id, session_id
        ) VALUES (
            :channel_event_id, :channel_event_off, :channel_event_len,
            :channel_event_action, :channel_event_ts, :channel_id, :session_id
        )
    `,
    "channel_event_update": `
        UPDATE channel_events
        SET channel_event_id = :channel_event_id,
            channel_event_off = :channel_event_off,
            channel_event_len = :channel_event_len,
            channel_event_action = :channel_event_action,
            channel_event_ts = :channel_event_ts,
            channel_id = :channel_id,
            session_id = :session_id
        WHERE channel_event_id = :channel_event_id
    `,
    "channel_event_by_id": `
    	SELECT * FROM channel_events WHERE channel_event_id = ?
    `,
    "client_insert": `
        INSERT INTO clients (
            client_id, client_name, client_type, client_cert, created_at,
            updated_at, revoked_at, operation_id, last_upn, last_reason
        ) VALUES (
            :client_id, :client_name, :client_type, :client_cert, :created_at,
            :updated_at, :revoked_at, :operation_id, :last_upn, :last_reason
        )
    `,
    "client_update": `
        UPDATE clients
        SET client_id = :client_id,
            client_name = :client_name,
            client_type = :client_type,
            client_cert = :client_cert,
            created_at = :created_at,
            updated_at = :updated_at,
            revoked_at = :revoked_at,
            operation_id = :operation_id,
            last_upn = :last_upn,
            last_reason = :last_reason
        WHERE client_id = :client_id
    `,
    "client_by_id": `
    	SELECT * FROM clients WHERE client_id = ?
    `,
    "client_by_name": `
    	SELECT * FROM clients WHERE client_name = ?
    `,
    "clients_by_limit": `
    	SELECT * FROM clients
    	ORDER BY updated_at DESC LIMIT ?
    `,
    "client_names_by_limit": `
    	SELECT client_name FROM clients
    	ORDER BY updated_at DESC LIMIT ?
    `,
    "clients_by_filter": `
    	SELECT * FROM clients
    	WHERE client_name LIKE ? 
    	ORDER BY updated_at DESC LIMIT ?
    `,
    "implant_insert": `
        INSERT INTO implants (
            implant_id, build_id
        ) VALUES (
            :implant_id, :build_id
        )
    `,
    "implant_update": `
        UPDATE implants
        SET implant_id = :implant_id,
            build_id = :build_id
        WHERE implant_id = :implant_id
    `,
    "implant_by_id": `
    	SELECT * FROM implants WHERE implant_id = ?
    `,
    "implant_by_name": `
    	SELECT * FROM implants WHERE implant_name = ?
    `,
    "implants_by_filter": `
    	SELECT * FROM implants
    	WHERE implant_name LIKE ? LIMIT ?
    `,
    "operation_insert": `
        INSERT INTO operations (
            operation_id, operation_name, operation_desc, started_at, stopped_at
        ) VALUES (
            :operation_id, :operation_name, :operation_desc, :started_at,
            :stopped_at
        )
    `,
    "operation_update": `
        UPDATE operations
        SET operation_id = :operation_id,
            operation_name = :operation_name,
            operation_desc = :operation_desc,
            started_at = :started_at,
            stopped_at = :stopped_at
        WHERE operation_id = :operation_id
    `,
    "operation_by_id": `
    	SELECT * FROM operations WHERE operation_id = ?
    `,
    "operation_by_name": `
    	SELECT * FROM operations WHERE operation_name = ?
    `,
    "operations_by_limit": `
    	SELECT * FROM operations
    	ORDER BY started_at DESC LIMIT ?
    `,
    "operation_names_by_limit": `
    	SELECT operation_name FROM operations
    	ORDER BY started_at DESC LIMIT ?
    `,
    "operations_by_filter": `
    	SELECT * FROM operations
    	WHERE operation_name LIKE ? 
    	ORDER BY started_at DESC LIMIT ?
    `,
    "operator_insert": `
        INSERT INTO operators (
            operator_id, blueprint_id, implant_id
        ) VALUES (
            :operator_id, :blueprint_id, :implant_id
        )
    `,
    "operator_update": `
        UPDATE operators
        SET operator_id = :operator_id,
            blueprint_id = :blueprint_id,
            implant_id = :implant_id
        WHERE operator_id = :operator_id
    `,
    "operator_by_id": `
    	SELECT * FROM operators WHERE operator_id = ?
    `,
    "operator_by_name": `
    	SELECT * FROM operators WHERE operator_name = ?
    `,
    "operators_by_filter": `
    	SELECT * FROM operators
    	WHERE operator_name LIKE ? LIMIT ?
    `,
    "session_insert": `
        INSERT INTO sessions (
            session_id, client_id, version, stop_reason, started_at, updated_at,
            stopped_at, user_name, host_name, sock_ip, sock_port
        ) VALUES (
            :session_id, :client_id, :version, :stop_reason, :started_at,
            :updated_at, :stopped_at, :user_name, :host_name, :sock_ip, :sock_port
        )
    `,
    "session_update": `
        UPDATE sessions
        SET session_id = :session_id,
            client_id = :client_id,
            version = :version,
            stop_reason = :stop_reason,
            started_at = :started_at,
            updated_at = :updated_at,
            stopped_at = :stopped_at,
            user_name = :user_name,
            host_name = :host_name,
            sock_ip = :sock_ip,
            sock_port = :sock_port
        WHERE session_id = :session_id
    `,
    "session_by_id": `
    	SELECT * FROM sessions WHERE session_id = ?
    `,
    "sessions_by_limit": `
    	SELECT * FROM sessions
    	ORDER BY updated_at DESC LIMIT ?
    `,
    }