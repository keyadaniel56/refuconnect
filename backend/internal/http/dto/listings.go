package dto

type ListQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
	Q        string `form:"q"`
	Location string `form:"location"`
	Category string `form:"category"`
	Verified *bool  `form:"verified"`
}
