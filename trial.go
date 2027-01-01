package licensing

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// Trial is the record of a trial's start. The application stores it as it is.
type Trial struct {
	StartedAt time.Time `json:"started_at"`
	InstallID string    `json:"install_id"`
	MAC       string    `json:"mac"`
}

// NewTrial starts a trial at t with a random install ID.
func (pr *Product) NewTrial(t time.Time) Trial {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	tr := Trial{StartedAt: t.UTC().Truncate(time.Second), InstallID: hex.EncodeToString(b)}
	tr.MAC = pr.trialMAC(tr)
	return tr
}

func (pr *Product) trialMAC(t Trial) string {
	m := hmac.New(sha256.New, []byte(pr.cfg.TrialSalt))
	m.Write([]byte(t.InstallID + "|" + t.StartedAt.UTC().Format(time.RFC3339)))
	return hex.EncodeToString(m.Sum(nil))
}

// TrialValid reports whether t is an untampered record of this product.
func (pr *Product) TrialValid(t Trial) bool {
	return t.InstallID != "" && !t.StartedAt.IsZero() && hmac.Equal([]byte(t.MAC), []byte(pr.trialMAC(t)))
}

// TrialEnds returns when the trial t ends. The days are counted in UTC, so a
// change to or from daylight saving time does not make one longer or shorter.
func (pr *Product) TrialEnds(t Trial) time.Time {
	return t.StartedAt.UTC().AddDate(0, 0, pr.cfg.TrialDays).In(t.StartedAt.Location())
}
