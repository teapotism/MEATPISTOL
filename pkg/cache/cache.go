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

package cache

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/golang/groupcache"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/sfdcsec/meatpistol/pkg/models"
)

const (
	ClientKey     = "c"
	CollectionKey = "d"
	ChannelKey    = "x"
	SessionKey    = "z"
	BlueprintKey  = "b"
	OperationKey  = "o"
	notFound      = "<null>"
)

// TODO(ceyx): this cache is a bit overkill for uuid -> string
//             but it's nice if we start utilising the static
//             model data. consider whether to add a simpler
//             uuid->string cache that can be updated if needed

var (
	DB *sqlx.DB
)

// Cache encoding of object -> bytes.
func encode(o interface{}) ([]byte, error) {
	return json.Marshal(o)
}

// Cache decoding of bytes -> object.
func decode(b []byte, o interface{}) error {
	return json.Unmarshal(b, o)
}

// Resolve cache stores static db objects for UUID -> String conversion.
var resolve = groupcache.NewGroup("resolve", 64<<20, groupcache.GetterFunc(
	func(ctx groupcache.Context, k string, s groupcache.Sink) error {

		// split category and uuid
		fields := strings.Fields(k)
		if len(fields) != 2 {
			panic("invalid resolve cache key - " + k)
		}

		// parse uuid
		id, err := uuid.Parse(fields[1])
		if err != nil {
			panic("unable to parse uuid")
		}

		// fetch respective db record
		var obj interface{}
		switch fields[0] {
		case ClientKey:
			obj, err = models.ClientByID(DB, id)
		case CollectionKey:
			obj, err = models.CollectionByID(DB, id)
		case ChannelKey:
			obj, err = models.ChannelByID(DB, id)
		case SessionKey:
			obj, err = models.SessionByID(DB, id)
		case BlueprintKey:
			obj, err = models.BlueprintByID(DB, id)
		case OperationKey:
			obj, err = models.OperationByID(DB, id)
		default:
			panic("invalid cache key - " + fields[0])
		}
		if err != nil {
			return err
		}

		// encode object to bytes
		data, err := encode(obj)
		if err != nil {
			return err
		}
		s.SetBytes(data)

		return nil
	}),
)

func UseResolvers(db *sqlx.DB) {
	DB = db
	models.ClientResolve = ClientResolve
	models.CollectionResolve = CollectionResolve
	models.ChannelResolve = ChannelResolve
	models.SessionResolve = SessionResolve
	models.BlueprintResolve = BlueprintResolve
	models.OperationResolve = OperationResolve
}

// Retrieve cached session details.
func get(ctx context.Context, k string, i interface{}) error {

	// send cache request (populates cache on first request)
	var data []byte
	if err := resolve.Get(ctx, k,
		groupcache.AllocatingByteSliceSink(&data)); err != nil {
		return err
	}

	// decode client from bytes
	if err := decode(data, i); err != nil {
		return err
	}

	return nil
}

// getters uuid -> object

func GetClient(clientID uuid.UUID) *models.Client {
	c := &models.Client{}
	if err := get(context.TODO(), ClientKey+" "+clientID.String(), c); err != nil {
		return nil
	}
	return c
}

func GetCollection(collectionID uuid.UUID) *models.Collection {
	c := &models.Collection{}
	if err := get(context.TODO(), CollectionKey+" "+collectionID.String(), c); err != nil {
		return nil
	}
	return c
}

func GetChannel(channelID uuid.UUID) *models.Channel {
	c := &models.Channel{}
	if err := get(context.TODO(), ChannelKey+" "+channelID.String(), c); err != nil {
		return nil
	}
	return c
}

func GetSession(sessionID uuid.UUID) *models.Session {
	s := &models.Session{}
	if err := get(context.TODO(), SessionKey+" "+sessionID.String(), s); err != nil {
		return nil
	}
	return s
}

func GetBlueprint(blueprintID uuid.UUID) *models.Blueprint {
	b := &models.Blueprint{}
	if err := get(context.TODO(), BlueprintKey+" "+blueprintID.String(), b); err != nil {
		return nil
	}
	return b
}

func GetOperation(operationID uuid.UUID) *models.Operation {
	o := &models.Operation{}
	if err := get(context.TODO(), OperationKey+" "+operationID.String(), o); err != nil {
		return nil
	}
	return o
}

// resolvers uuid -> string

func ClientResolve(clientID uuid.UUID) string {
	if c := GetClient(clientID); c != nil {
		return c.Name
	}
	return notFound
}

func CollectionResolve(collectionID uuid.UUID) string {
	if s := GetCollection(collectionID); s != nil {
		return s.Name
	}
	return notFound
}

func ChannelResolve(channelID uuid.UUID) string {
	if c := GetChannel(channelID); c != nil {
		return c.Name
	}
	return notFound
}

func SessionResolve(sessionID uuid.UUID) string {
	if s := GetSession(sessionID); s != nil {
		if c := GetClient(s.ClientID); c != nil {
			return c.Name
		}
	}
	return notFound
}

func BlueprintResolve(blueprintID uuid.UUID) string {
	if b := GetBlueprint(blueprintID); b != nil {
		return b.Name
	}
	return notFound
}

func OperationResolve(operationID uuid.UUID) string {
	if o := GetOperation(operationID); o != nil {
		return o.Name
	}
	return notFound
}
