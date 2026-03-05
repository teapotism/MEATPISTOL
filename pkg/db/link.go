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
	"bytes"
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/sfdcsec/meatpistol/pkg/meatpistol"
	"github.com/sfdcsec/meatpistol/pkg/models"
	"github.com/sfdcsec/pkg/log"
	"github.com/ttacon/chalk"
)

// Global link map.
var (
	Links = LinkMap{
		m: make(map[uuid.UUID]*Link, 0),
	}
)

// Link represents an active client gRPC connection.
type Link struct {
	sync.Mutex
	Msg     *mp.ConsoleMsg
	Client  *models.Client  // id,name,type
	Session *models.Session // id,started_at,sock,upn
	Stream  mp.Link_KeepAliveServer
	die     chan error
	b       []byte
}

// Map for managing Links.
type LinkMap struct {
	m map[uuid.UUID]*Link
	sync.Mutex
}

func NewLink(c *models.Client, s *models.Session, x mp.Link_KeepAliveServer, die chan error) *Link {
	return &Link{
		Client:  c,
		Session: s,
		Stream:  x,
		die:     die,
	}
}

// Forcefully disconnect client by name.
func (m *LinkMap) Revoke(name string) bool {
	for _, v := range Links.m {
		if v.Client.Name == name {
			v.die <- errors.New("client revoked")
			return true
		}
	}
	return false
}

// Retrieve link using associated session ID.
func (m *LinkMap) Get(id uuid.UUID) (*Link, bool) {
	m.Lock()
	defer m.Unlock()
	l, ok := m.m[id]
	return l, ok
}

// Retrieve's first link it finds for given client.
func (m *LinkMap) GetClient(id uuid.UUID) (*Link, bool) {
	m.Lock()
	defer m.Unlock()
	for _, v := range m.m {
		if v.Client.ID == id {
			return v, true
		}
	}
	return nil, false
}

// Register session ID with associated link.
func (m *LinkMap) Set(id uuid.UUID, link *Link) {
	m.Lock()
	defer m.Unlock()
	m.m[id] = link
}

// Remove link from map.
func (m *LinkMap) Delete(id uuid.UUID) {
	m.Lock()
	defer m.Unlock()
	delete(m.m, id)
}

// Return all session ID's for active links of a certain client type.
func (m *LinkMap) Filter(t models.ClientType) (r []uuid.UUID) {
	m.Lock()
	defer m.Unlock()
	for id, link := range m.m {
		if link.Client.Type == t {
			r = append(r, id)
		}
	}
	return
}

// Broadcast link msg to list of session ID's.
func (m *LinkMap) Broadcast(ids []uuid.UUID, msg string) []error {
	m.Lock()
	defer m.Unlock()

	var errs []error
	for _, id := range ids {

		// retrieve link
		link, ok := m.m[id]
		if !ok {
			errs = append(errs, errors.New("invalid link"))
			break
		}

		// send message
		if _, err := link.Write([]byte(msg)); err != nil {
			errs = append(errs, err)
		}
	}

	return errs
}

// Helper function to send prompt update message to operator.
func (l *Link) SetPrompt(s string) error {
	return l.Stream.Send(&mp.LinkMsg{M: map[uint32]string{
		mp.PromptTag: s,
	}})
}

// Link io.Writer interface, it is line buffered.
func (l *Link) Write(b []byte) (int, error) {
	l.Lock()
	defer l.Unlock()

	// add bytes to buffer
	l.b = append(l.b, b...)

	// send buffered lines
	for i := bytes.IndexByte(l.b, byte('\n')); i >= 0; i = bytes.IndexByte(l.b, byte('\n')) {
		if err := l.echoBytes(l.b[:i+1]); err != nil {
			return 0, err
		}
		l.b = l.b[i+1:]
	}

	return len(b), nil
}

// Helper function to write formatted output to link.
func (l *Link) Printf(format string, a ...interface{}) {
	fmt.Fprintf(l, format, a...)
}

// Helper function to send bytes as an 'echo' link message.
func (l *Link) echoBytes(b []byte) error {
	m := &mp.LinkMsg{M: map[uint32]string{
		mp.EchoTag: string(b),
	}}
	return l.Stream.Send(m)
}

// Helper function to flush line buffer.
func (l *Link) Flush() (err error) {
	_, err = l.Write([]byte("\n"))
	return
}

// Helper function to set prompt to implant.
func (l *Link) SetImplantPrompt(s string) {
	paren := chalk.White.NewStyle()
	text := chalk.Yellow.NewStyle()
	l.SetPrompt(paren.Style("<") + text.Style(s) + paren.Style(">"))
}

// Helper function to set prompt to blueprint.
func (l *Link) SetBlueprintPrompt(s string) {
	paren := chalk.White.NewStyle()
	text := chalk.Cyan.NewStyle()
	l.SetPrompt(paren.Style("(") + text.Style(s) + paren.Style(")"))
}

// Helper function to create initial session request.
func SessionRequest() mp.LinkMsg {
	upn := models.QueryUPN()
	m := mp.LinkMsg{M: map[uint32]string{
		mp.UserTag: upn.User,
		mp.HostTag: upn.Host,
	}}
	return m
}

// Create new meatpistol client session.
func OpenSession(m *mp.LinkMsg, x mp.Link_KeepAliveServer, die chan error) (*models.Session, error) {

	// extract upn
	var upn models.UPN
	upn.User, _ = m.M[mp.UserTag]
	upn.Host, _ = m.M[mp.HostTag]
	if upn.User == "" || upn.Host == "" {
		return nil, errors.New("invalid request")
	}

	// extract peer info
	name, addr := PeerFromContext(x.Context())
	if len(name) == 0 || len(addr) == 0 {
		return nil, errors.New("invalid peer")
	}
	sock := models.StringToSockAddr(addr)

	// validate client
	c, err := models.ClientByName(DB, name)
	if err != nil {
		return nil, err
	}
	if !c.Valid() {
		return nil, errors.New("client has been revoked")
	}

	// create new session, add to database
	ver, _ := m.M[mp.VersionTag]
	s := models.NewSession(c.ID, upn, sock, ver)
	if err := s.Insert(DB); err != nil {
		return nil, err
	}

	// update upn and clear reason
	c.LastUPN = upn.String()
	c.LastReason = ""
	if err := c.Update(DB); err != nil {
		return nil, err
	}

	// register session link
	link := NewLink(c, s, x, die)
	Links.Set(s.ID, link)

	// send session details to client
	if err := x.Send(&mp.LinkMsg{M: map[uint32]string{
		mp.SessionTag: s.ID.String(),
		mp.PromptTag:  "",
	}}); err != nil {
		Links.Delete(s.ID)
		return nil, err
	}

	// TODO(ceyx): construct prompt and send it with session details
	// fetch implant client
	implant, _ := models.ActiveImplant(DB, c.ID)

	// fetch blueprint
	bp, _ := models.ActiveBlueprint(DB, c.ID)

	// set prompt as appropriate
	if implant != nil && implant.IsConnected() {
		link.SetImplantPrompt(implant.Name)
	} else if bp != nil {
		link.SetBlueprintPrompt(bp.Name)
	}

	// log client connection
	log.WithFields(log.Fields{
		"session": s.ID.String(),
		"client":  c.Name,
		"addr":    sock.String(),
		"upn":     upn.String(),
	}).Info("Session Started")

	// create connected msg
	green := chalk.Green.NewStyle()
	msg := fmt.Sprintf(green.Style("<%s> %s connected from %s\n"),
		c.Name, upn.String(), sock.String())

	// remove operator who just connected so they don't see their own
	// connect message - it seems weird otherwise.
	ids := Links.Filter(models.CLIENT_OPERATOR)
	for i, id := range ids {
		if id == s.ID {
			ids[i] = ids[len(ids)-1]
			ids = ids[:len(ids)-1]
			break
		}
	}

	// finally broadcast msg
	errs := Links.Broadcast(ids, msg)
	for _, e := range errs {
		log.WithError(e).Debug("Link::Broadcast")
	}

	return s, nil
}

// Stop active meatpistol client session.
func StopSession(sessionID uuid.UUID, reason string) error {

	// delete link
	Links.Delete(sessionID)

	// retrieve session
	s, err := models.SessionByID(DB, sessionID)
	if err != nil {
		return err
	}

	// retrieve client
	c, err := models.ClientByID(DB, s.ClientID)
	if err != nil {
		return err
	}

	// set session stop time
	s.Stop(reason)

	// update and save session info
	if err := s.Update(DB); err != nil {
		return err
	}

	// update and save client info
	c.LastReason = reason
	if err := c.Update(DB); err != nil {
		return err
	}

	// log client disconnection
	log.WithFields(log.Fields{
		"upn":       s.UPN.String(),
		"session":   s.ID.String(),
		"sock_addr": s.SockAddr.String(),
		"reason":    reason,
	}).Info("Session::Stop")

	// broadcast msg
	yellow := chalk.Blue.NewStyle()
	msg := fmt.Sprintf(yellow.Style("<%s> %s disconnected from %s (%s)\n"),
		c.Name, s.UPN.String(), s.SockAddr.String(), reason)
	errs := Links.Broadcast(Links.Filter(models.CLIENT_OPERATOR), msg)
	for _, e := range errs {
		log.WithError(e).Info("Link::Broadcast")
	}

	return nil
}

// Helper function to retrieve link for active implant of operator.
func ActiveImplantLink(clientID uuid.UUID) (*Link, error) {

	// fetch active implant for link's operator
	i, err := models.ActiveImplant(DB, clientID)
	if err != nil {
		return nil, err
	}

	// get link to implant, if connected
	ilink, ok := Links.GetClient(i.ID)
	if !ok {
		return nil, errors.New("link not active " + i.ID.String())
	}

	return ilink, nil
}

// Helper function to send implant command.
func ImplantRun(link *Link, cmd uint32, args map[uint32]string) error {
	if err := link.Stream.Send(&mp.LinkMsg{
		Code: cmd,
		M:    args,
	}); err != nil {
		return err
	}
	return nil
}
