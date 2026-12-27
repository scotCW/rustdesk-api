package model

import "time"

type ShareRecord struct {
	IdModel
	UserId       uint   `json:"user_id" gorm:"default:0;not null;index"`
	PeerId       string `json:"peer_id" gorm:"default:'';not null;index"`
	ShareToken   string `json:"-" gorm:"default:'';not null;index"`
	PasswordType string `json:"password_type" gorm:"default:'';not null;"`
	Password     string `json:"-" gorm:"default:'';not null;"`
	Expire       int64  `json:"expire" gorm:"default:0;not null;"`
	TimeModel
}

// Expired reports whether the share link has run out; 0 means it never does.
func (sr *ShareRecord) Expired(now time.Time) bool {
	return sr.Expire != 0 && time.Time(sr.CreatedAt).Add(time.Second*time.Duration(sr.Expire)).Before(now)
}

// ShareRecordList share record list
type ShareRecordList struct {
	ShareRecords []*ShareRecord `json:"list,omitempty"`
	Pagination
}
