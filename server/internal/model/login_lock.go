package model

// LoginLock is independent of User so profile writes cannot undo a lock.
// Decimal text avoids the 64-bit duration and timestamp limits.
type LoginLock struct {
	UserID          uint `gorm:"primaryKey;autoIncrement:false"`
	Failures        int
	PreviousMinutes string `gorm:"type:text"`
	Minutes         string `gorm:"type:text"`
	UntilMillis     string `gorm:"type:text"`
}
