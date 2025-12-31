package master

import (
	"time"
)

type MasterModel struct {
	MasterId           uint      `gorm:"column:master_id"`
	MasterName         string    `gorm:"column:master_name"`
	MasterStatus       string    `gorm:"column:master_status"`
	MasterScheduleTime time.Time `gorm:"column:master_schedule_time"`
}
