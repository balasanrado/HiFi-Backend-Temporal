package master

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type MasterActivity struct {
	DB *gorm.DB
}

// 🔹 Minimal read-only struct

func (a *MasterActivity) ProcessMaster(
	ctx context.Context,
	masterID uint,
) error {

	var master MasterModel

	err := a.DB.Table("masters").
		Where("master_id = ?", masterID).
		First(&master).Error

	if err != nil {
		return err
	}

	// ✅ OUTPUT
	fmt.Println("================================")
	fmt.Println("MasterID:", master.MasterId)
	fmt.Println("MasterName:", master.MasterName)
	fmt.Println("MasterStatus:", master.MasterStatus)
	fmt.Println("MasterScheduleTime:", master.MasterScheduleTime)
	fmt.Println("================================")

	return nil
}
