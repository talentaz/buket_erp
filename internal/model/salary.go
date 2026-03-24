package model

import "time"

type Salary struct {
	ID             int       `gorm:"primary_key" json:"id"`
	UserID         int       `gorm:"foreignkey:user_id;references:id" json:"user_id"`
	CreatedByID    int       `gorm:"foreignkey:created_by_id;references:id" json:"created_by_id"`
	UserGroupID    int       `gorm:"foreignkey:user_group_id;references:id" json:"user_group_id"`
	TotalAmount    int       `json:"total_amount"`
	EffectiveDate  string    `json:"effective_date"`
	WorkDay        float32   `json:"work_day"`
	Revenue        int       `json:"revenue"`
	Defect         int       `json:"defect"`
	Prepay         int       `json:"prepay"`
	User           *User     `gorm:"foreignkey:user_id;references:id" json:"user"`
	Group          *Group    `gorm:"foreignkey:user_group_id;references:id" json:"user_group"`
	Vacation       float32   `json:"vacation"`
	VacationActive bool      `json:"vacation_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
