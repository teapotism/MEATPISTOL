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

package go_file

import (
	"context"
	"io"
	"os"

	"github.com/pkg/errors"

	"github.com/sfdcsec/meatpistol/modules/api/golang"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/pkg/path"
)

// DO NOT REMOVE. Called by go-core-module to register commands.
func Register() error {

	// DOWNLOAD_FILE
	api.Core.Handle(mp.CmdDownloadFile,
		func(ctx context.Context, args ...interface{}) error {
			//m := args[0].(map[uint32]string)
			return errors.New("not implemented")
		},
	)

	// PUT_FILE
	api.Core.Handle(mp.CmdPutFile,
		func(ctx context.Context, args ...interface{}) error {
			m := args[0].(map[uint32]string)

			// open file
			filename := path.Std(m[mp.FileTag])
			f, err := os.Create(filename)
			if err != nil {
				return err
			}
			defer f.Close()

			// open communication channel
			ch, err := api.Core.Attach(m[mp.ChannelReadTag], "")
			if err != nil {
				return err
			}
			defer ch.Close()

			// copy file to stream
			if _, err := io.Copy(f, ch); err != nil {
				return err
			}

			return nil
		},
	)

	// GET_FILE
	api.Core.Handle(mp.CmdGetFile,
		func(ctx context.Context, args ...interface{}) error {
			m := args[0].(map[uint32]string)

			// open file
			filename := path.Std(m[mp.FileTag])
			f, err := os.Open(filename)
			if err != nil {
				return errors.Wrap(err, "open "+filename)
			}
			defer f.Close()

			// open transfer stream
			ch, err := api.Core.Attach("", m[mp.ChannelWriteTag])
			if err != nil {
				return errors.Wrap(err, "attach")
			}
			defer ch.Close()

			// copy file to stream
			_, err = io.Copy(ch, f)
			if err != nil {
				return errors.Wrap(err, "copy")
			}

			return nil
		},
	)

	return nil
}
