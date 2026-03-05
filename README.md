# Meatpistol: Modular malware implant framework for red teams

[![][license img]][license]

![Logo](https://github.com/sfdcsec/meatpistol/blob/master/logo.png)

# **Hello friend,** 

Thanks for checking out Meatpistol! What started out as a basic command-line tool for automating C2 infrastructure spinup and modular malware compilation has over time grown into a platform we've successfully used for coordinating our internal red team operations.

Things are still (very) rough right now, but we're committed to continued development. The project currently has one full-time author/developer `ceyx`, but we're excited to welcome external collaborators so that we can collectively create a red teaming tool that's kickass for all!

Feature requests, bug reports or other development related discussions can be submitted as issues on this github repo. If you haven't already, feel free to join the [meatpistol google group](https://groups.google.com/forum/#!forum/meatpistol).

## Status

**Alpha(AF)**. Functionality is known to be broken, missing or incomplete. Command and file format changes are still planned. The repository is open to solicit feedback and contributions from the community. Please see below for feedback and contribution guidelines.

Meatpistol has rough edges, and is not yet suitable for non-technical users.

## Usage Guide for Operators

https://github.com/sfdcsec/meatpistol/wiki/Usage-Guide

## Server Installation

https://github.com/sfdcsec/meatpistol/wiki/Server-Install

## Quickstart Guide

Install Docker (we need `docker` and `docker-compose`)

    https://docs.docker.com/engine/installation/#supported-platforms
    
Install Golang (Linux)

    $ cd /tmp
    $ wget https://storage.googleapis.com/golang/go1.8.1.linux-amd64.tar.gz 
    $ tar -C /usr/local -xzf go1.8.1.linux-amd64.tar.gz
    
Install Golang (OSX)

    $ cd /tmp
    $ wget https://storage.googleapis.com/golang/go1.8.1.darwin-amd64.tar.gz
    $ tar -C /usr/local -xzf go1.8.1.darwin-amd64.tar.gz 

Add environment variables (~/.profile or ~/.bashrc is a sane choice)

    export GOPATH=$HOME
    export MEATPISTOL_PATH=$GOPATH/src/github.com/sfdcsec/meatpistol
    export MEATPISTOL_MODS=$MEATPISTOL_PATH/modules
    export PATH=$PATH:/usr/local/go/bin:$GOPATH/bin
    export DATABASE_URL=postgres://mpfd:runthemeat@localhost:5432/mpdb?sslmode=disable

Get the tool via GitHub - ('go get' is trickier for private repos, so we avoid for now)

    $ mkdir -p ~/src/github.com/sfdcsec/
    $ cd ~/src/github.com/sfdcsec
    $ git clone github.com/sfdcsec/meatpistol
    $ cd meatpistol

Install dependencies 

    $ make deps

Start up the database

    $ make db

Build and install meatpistol tooling (gocfg, godark etc.)

    $ make install

Compile server to run locally (or use `docker-compose up`)

    $ cd ./cmd/mpfd
    $ go build
    $ ./mpfd

Compile and run client locally

    $ cd ./cmd/mpfconsole
    $ go build
    $ ./mpfconsole

Note that the network and file formats are not finalised, and will likely change before release. We make no compatibility guarantees for the time being, however, any module contributions accepted into the repo will receive official support to update them after any future changes if required.

## Feedback

Feedback is greatly appreciated. At this stage, we are most interested in feedback centered on the user experience (UX) of the tool. Do you have workflows that the tool supports well, or doesn't support at all? Do any of the commands have surprising effects, output, or results? Please check the existing issues and FAQ to see if your feedback has already been reported before creating a new issue.

## Contributing

Contributions are greatly appreciated. The maintainers actively manage the issues list, and try to highlight issues suitable for newcomers. The project follows the typical GitHub pull request model. See CONTRIBUTING.md for more details. Before starting any work, please either comment on an existing issue, or file a new one.

## LICENSE

Copyright 2017 Meatpistol Authors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

<http://www.apache.org/licenses/LICENSE-2.0>

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

[travis]:https://travis-ci.com/sfdcsec/meatpistol
[travis img]:https://travis-ci.com/sfdcsec/meatpistol.svg?token=Sv6sM6F1oAzYBb5WWmiK&branch=master

[coveralls]:https://coveralls.io/github/sfdcsec/meatpistol
[coveralls img]:https://coveralls.io/repos/github/sfdcsec/meatpistol/badge.svg?t=uMSZj5

[license]:LICENSE
[license img]:https://img.shields.io/badge/license-Apache%202-blue.svg?style=flat
