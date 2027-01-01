package server

import (
	"bytes"
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/i-ebraheem/go-licensing"
	"github.com/i-ebraheem/go-licensing/internal/filelock"
)

// Customer is one customer in the seller's list.
type Customer struct {
	Code         string    `json:"code"`       // activation code given to the customer
	LicenseID    string    `json:"license_id"` // ID inside the customer's licences
	Company      string    `json:"company"`
	Customer     string    `json:"customer,omitempty"` // contact person
	Plan         string    `json:"plan"`               // see seller.ForPlan
	Until        string    `json:"until"`              // YYYY-MM-DD, see seller.ForPlan
	Machines     int       `json:"machines"`           // how many machines may activate
	Clients      int       `json:"clients,omitempty"`
	Features     []string  `json:"features,omitempty"`
	Fingerprints []string  `json:"fingerprints,omitempty"` // the machines that did
	Disabled     bool      `json:"disabled,omitempty"`
	Notes        string    `json:"notes,omitempty"` // for the seller; not in the licence
	Created      time.Time `json:"created"`
	LastSeen     time.Time `json:"last_seen,omitzero"`
}

// Customers is the seller's list.
type Customers []*Customer

// ByCode finds a customer by activation code, however it is typed; nil if none.
func (l Customers) ByCode(code string) *Customer {
	n := licensing.NormalizeFingerprint(code)
	for _, c := range l {
		if n != "" && licensing.NormalizeFingerprint(c.Code) == n {
			return c
		}
	}
	return nil
}

// ByLicense finds a customer by licence ID; nil if none.
func (l Customers) ByLicense(id string) *Customer {
	for _, c := range l {
		if id != "" && c.LicenseID == id {
			return c
		}
	}
	return nil
}

// NewCode returns an activation code: 80 random bits as XXXX-XXXX-XXXX-XXXX.
func NewCode() string {
	b := make([]byte, 10)
	_, _ = rand.Read(b)
	c := base32.StdEncoding.EncodeToString(b)
	return c[:4] + "-" + c[4:8] + "-" + c[8:12] + "-" + c[12:]
}

// Registry is a customer list in a JSON file. Several processes may use the
// same file, such as the running server and a command that records a payment.
type Registry struct{ Path string }

// Load reads the list. A missing file is an empty list.
func (r Registry) Load() (Customers, error) {
	if r.Path == "" {
		return nil, errors.New("no customers file given")
	}
	b, err := os.ReadFile(r.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var l Customers
	b = bytes.TrimPrefix(b, []byte("\ufeff")) // left by some editors
	if err := json.Unmarshal(b, &l); err != nil {
		return nil, fmt.Errorf("%s: %w", r.Path, err)
	}
	if err := l.check(); err != nil {
		return nil, fmt.Errorf("%s: %w", r.Path, err)
	}
	return l, nil
}

func (l Customers) check() error {
	if i := slices.Index(l, nil); i >= 0 {
		return fmt.Errorf("customer %d is null", i+1)
	}
	return nil
}

// Edit loads the list, calls edit and saves the result, while no other caller
// or process can edit it. Nothing is saved when edit returns an error. Fields
// of the file that Customer does not have are dropped.
func (r Registry) Edit(edit func(*Customers) error) error {
	if r.Path == "" {
		return errors.New("no customers file given")
	}
	unlock, err := filelock.Lock(r.Path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	if like, err := r.access(); err == nil {
		shareLock(r.Path+".lock", like) // first: a failed edit must not keep it from others
	}
	l, err := r.Load()
	if err != nil {
		return err
	}
	if err := edit(&l); err != nil {
		return err
	}
	if err := l.check(); err != nil {
		return err
	}
	return r.save(l)
}

// access describes who may use the list: the file, or its folder before there
// is one. New files follow it as far as the system allows, so that a command run
// by another user does not lock the server out.
func (r Registry) access() (os.FileInfo, error) {
	info, err := os.Stat(r.Path)
	if errors.Is(err, os.ErrNotExist) {
		return os.Stat(filepath.Dir(r.Path))
	}
	return info, err
}

// save replaces the file atomically: a crash never leaves half a list.
func (r Registry) save(l Customers) error {
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(r.Path), ".customers-*") // mode 0600
	if err != nil {
		return err
	}
	if like, err := r.access(); err == nil {
		shareList(tmp, like)
	}
	_, err = tmp.Write(append(b, '\n'))
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), r.Path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}
