package service

import (
	"github.com/lejianwen/rustdesk-api/v2/model"
	"gorm.io/gorm"
	"time"
)

type ShareRecordService struct {
}

// InfoById gets user info by user id
func (srs *ShareRecordService) InfoById(id uint) *model.ShareRecord {
	u := &model.ShareRecord{}
	DB.Where("id = ?", id).First(u)
	return u
}

func (srs *ShareRecordService) List(page, pageSize uint, where func(tx *gorm.DB)) (res *model.ShareRecordList) {
	res = &model.ShareRecordList{}
	res.Page = int64(page)
	res.PageSize = int64(pageSize)
	tx := DB.Model(&model.ShareRecord{})
	if where != nil {
		where(tx)
	}
	tx.Count(&res.Total)
	tx.Scopes(Paginate(page, pageSize))
	tx.Find(&res.ShareRecords)
	return
}

// Create create
func (srs *ShareRecordService) Create(u *model.ShareRecord) error {
	res := DB.Create(u).Error
	return res
}
func (srs *ShareRecordService) Delete(u *model.ShareRecord) error {
	return DB.Delete(u).Error
}

// Update update
func (srs *ShareRecordService) Update(u *model.ShareRecord) error {
	return DB.Model(u).Updates(u).Error
}

func (srs *ShareRecordService) BatchDelete(ids []uint) error {
	return DB.Where("id in (?)", ids).Delete(&model.ShareRecord{}).Error
}

// ClearExpiredPasswords forgets the device passwords of expired share links; the records stay.
func (srs *ShareRecordService) ClearExpiredPasswords() error {
	var records []*model.ShareRecord
	if err := DB.Where("password <> '' and expire > 0").Find(&records).Error; err != nil {
		return err
	}
	var ids []uint
	now := time.Now()
	for _, r := range records {
		if r.Expired(now) {
			ids = append(ids, r.Id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return DB.Model(&model.ShareRecord{}).Where("id in ?", ids).Update("password", "").Error
}
