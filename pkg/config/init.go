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

package config

import (
	"crypto/tls"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"google.golang.org/grpc/grpclog"

	"github.com/juju/errors"
	"github.com/sfdcsec/meatpistol/pkg/cache"
	"github.com/sfdcsec/meatpistol/pkg/db"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/meatpistol/pkg/models"
	"github.com/sfdcsec/pkg/amazon"
	"github.com/sfdcsec/pkg/cloud"
	"github.com/sfdcsec/pkg/crypto"
	"github.com/sfdcsec/pkg/google"
	"github.com/sfdcsec/pkg/log"
	"github.com/sfdcsec/pkg/path"
	"github.com/sfdcsec/pkg/std"
)

var (
	C          Config
	TLS        *tls.Config
	Identity   *crypto.Identity
	IdentityCA *crypto.Identity
)

type Options struct {
	IdentityFile string
	Verbose      bool
	LoadConfig   bool
	LoadLog      bool
	LoadPKI      bool
	LoadNames    bool
	LoadCloud    bool
	LoadModules  bool
	LoadNetwork  bool
	LoadCommands bool
	LoadDatabase bool
	DatabaseWipe bool
}

// Initialise meatpistol systems according to provided options.
// This is used by packages for testing, but also mpfd itself.
func Init(o Options) error {

	// seed PRNG
	rand.Seed(time.Now().UnixNano())

	// TODO(ceyx): remove me, set default stream storage
	//streamdb.DefaultStorage = o.StreamStorage

	// init paths
	dir := filepath.Join(path.PlatformDir(), "meatpistol")
	path.Paths = path.NewMap(path.DefaultDir("MEATPISTOL_PATH", dir))
	path.Set(mp.BinPath, "bin")
	path.Set(mp.LogPath, "log")
	path.Set(mp.KeyPath, "key")
	path.Set(mp.CertPath, "cert")
	path.Set(mp.BuildPath, "build")
	path.Set(mp.ChannelPath, "channel")
	path.Set(mp.StoragePath, "storage")
	mp.ModulePath = path.DefaultDir("MEATPISTOL_MODS", filepath.Join(path.Dir(), "modules"))

	// init log
	logfile := path.Join(mp.LogPath, log.DefaultFilename())
	if o.LoadLog {
		log.SetFile(logfile)
		grpclog.SetLogger(log.GRPC())
	}
	if o.Verbose {
		log.SetDebug(true)
	}

	// show banner
	log.Info("Meatpistol Open Source Project")
	log.WithFields(log.Fields{
		"pid": os.Getpid(),
	}).Infof("%s", mp.Version())
	log.Debugf("PATH: %s", path.Dir())
	log.Debugf("MODS: %s", mp.ModulePath)
	log.Debugf("LOG:  %s", filepath.Base(logfile))
	log.Debugf("START: %s", time.Now().UTC().Format(time.RFC3339))

	// load config file
	if o.LoadConfig {
		configFile := path.JoinDir("mpfd.yml")
		if err := C.Load(configFile); err != nil {
			return errors.Trace(err)
		}
		log.Debug("CONFIG:\n" + C.String())
	}

	// certificate authority
	if o.LoadPKI {

		// load existing CA identity, if present
		caPem := path.Join(mp.CertPath, "ca.pem")
		serverPem := path.Join(mp.CertPath, "mpfd.pem")
		clientPem := path.Join(mp.CertPath, "mpfconsole.pem")
		ca, err := crypto.LoadIdentity(caPem)
		if err != nil {

			log.Info("Generating new Certificate Authority")

			// otherwise create new ca
			ca, err = crypto.DefaultRootCA()
			if err != nil {
				return errors.Trace(err)
			}

			// sign new server cert (mpfd)
			server, err := ca.NewServer("mpfd")
			if err != nil {
				return errors.Trace(err)
			}

			// sign new test client cert (mpfconsole)
			client, err := ca.NewClient("ricksanchez")
			if err != nil {
				return errors.Trace(err)
			}

			// create directory if we need to
			if err := path.MakeDirs(path.Get(mp.CertPath)); err != nil {
				return errors.Trace(err)
			}

			// save newly created ca identity file
			if err := ca.Save(caPem); err != nil {
				return errors.Trace(err)
			}

			// save newly created server identity file
			if err := server.Save(serverPem); err != nil {
				return errors.Trace(err)
			}

			// save newly created client identity file
			if err := client.Save(clientPem); err != nil {
				return errors.Trace(err)
			}
		}

		// set identity globals
		IdentityCA = ca
		log.WithFields(log.Fields{
			"expires": ca.Certificate.NotAfter.Format(time.RFC3339),
		}).Debug("Loaded Meatpistol CA")
	}

	if o.LoadNetwork {

		// load identity
		idFile := path.Join(mp.CertPath, o.IdentityFile)
		id, err := crypto.LoadIdentity(idFile)
		if err != nil {
			return errors.Trace(err)
		}

		// set identity
		Identity = id
		log.WithFields(log.Fields{
			"expires": id.Certificate.NotAfter.Format(time.RFC3339),
		}).Debug("Loaded Meatpistol Certificate")

		// load tls config
		tlsConfig, err := crypto.LoadTLSFromPEM(idFile)
		if err != nil {
			return errors.Trace(err)
		}
		TLS = tlsConfig
		//TLS.InsecureSkipVerify = true
	}

	// load name wordlist
	if o.LoadNames {
		wordlist := path.JoinDir("wordlist.txt")
		if err := std.AppendWordsFromFile(wordlist); err != nil {
			return errors.Trace(err)
		}
		log.WithFields(log.Fields{
			"count": std.WordCount(),
		}).Info("Loaded Meatpistol Wordlist")
	}

	// load meatpistol modules
	if o.LoadModules {

		fn := func(r rune) bool { return r == ':' }
		modPath := mp.ModulePath

		for _, dir := range strings.FieldsFunc(modPath, fn) {
			models.Modules.Scan(dir)
		}

		stats := models.Modules.Stats()

		log.WithFields(log.Fields{
			"loaded":  len(stats.Loaded),
			"failed":  len(stats.Errors),
			"runtime": stats.LoadTime.String(),
		}).Info("Loaded Meatpistol Modules")
	}

	// connect to cloud services
	if o.LoadCloud {

		// setup local storage as default
		cloud.C.SetStorage(cloud.NewLocalStorage(path.Get(mp.StoragePath)))

		// attempt to load google credentials
		googleFile := path.JoinDir(C.Google.CredentialFile)
		googleOpt, err := google.OptionsFromFile(googleFile)
		if err != nil {
			log.WithError(err).Error("Loading Google Credentials...")
		} else {

			// connect google integration
			googleOpt.CredentialFile = googleFile
			googleSvc, err := google.NewService(googleOpt)
			if err != nil {
				log.WithError(err).Error("Connecting to Google Services")
			}

			// test service connection
			if err := googleSvc.Ping(); err != nil {
				log.WithError(err).Error("google.Service.Ping()")
			} else {

				// attach google service to cloud manager
				cloud.C.SetStorage(googleSvc)
				cloud.C.SetShorten(googleSvc)
				log.Info("Connected to Google Services")
			}
		}

		// connect amazon if file exists
		amazonFile := path.JoinDir(C.Amazon.CredentialFile)
		amazonOpt, err := amazon.OptionsFromFile(amazonFile)
		if err != nil {
			log.WithError(err).Error("Loading Amazon Credentials...")
		} else {

			// connect amazon integration
			amazonSvc, err := amazon.NewService(amazonOpt)
			if err != nil {
				log.WithError(err).Error("Connecting to Amazon Services")
			}

			// test service connection
			if err := amazonSvc.Ping(); err != nil {
				log.WithError(err).Error("amazon.Service.Ping()")
			} else {

				// attach amazon service to cloud manager
				cloud.C.SetCompute(amazonSvc)
				log.Info("Connected to Amazon Services")
			}
		}
	}

	// connect to database
	if o.LoadDatabase {

		if err := db.Connect(os.Getenv("DATABASE_URL")); err != nil {
			return errors.Trace(err)
		}
		log.Info("Connected to PostgreSQL Database")

		// set cache db and resolvers
		cache.UseResolvers(db.DB)

		// wipe db, if needed
		if o.DatabaseWipe {
			log.Info("db.Wipe()")
			if err := db.Wipe(); err != nil {
				return errors.Trace(err)
			}
		}

		// create database schema if required
		schemaValid := db.SchemaValid()
		if !schemaValid {
			log.Info("db.ExecuteSchema()")
			if err := db.ExecuteSchema(db.Schema); err != nil {
				return errors.Trace(err)
			}
		}

		// prepare SQL statements
		startSQL := time.Now()
		if err := models.Prepare(db.DB); err != nil {
			return errors.Trace(err)
		}
		log.WithFields(log.Fields{
			"count":   len(models.Q),
			"runtime": time.Since(startSQL).String(),
		}).Info("Prepared SQL Statements")

		// populate database defaults, if schema was wiped
		if !schemaValid {
			log.Info("db.PopulateDefaults()")
			if err := db.PopulateDefaults(db.DB); err != nil {
				return errors.Trace(err)
			}
		}
	}

	return nil
}
