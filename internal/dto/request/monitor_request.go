package request

type CreateMonitorRequest struct {
	URL      string `json:"url" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Interval int    `json:"interval" binding:"required,min=1"`
}

type UpdateMonitorRequest struct {
	URL      string `json:"url"`
	Name     string `json:"name"`
	Interval int    `json:"interval" binding:"omitempty,min=1"`
}

