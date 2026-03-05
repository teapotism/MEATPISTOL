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

import (
	"context"

	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
)

// Retrieve peer information from context.
func PeerFromContext(ctx context.Context) (string, string) {

	// retrieve peer from context
	peer, ok := peer.FromContext(ctx)
	if !ok {
		return "", ""
	}

	// extract auth info from peer
	tlsInfo := peer.AuthInfo.(credentials.TLSInfo)
	name := tlsInfo.State.VerifiedChains[0][0].Subject.CommonName
	addr := peer.Addr.String()

	return name, addr
}
