package models

// basado en la api
type SslLabsInfo struct {
	EngineVersion        string   `json:"engineVersion"`
	CriteriaVersion      string   `json:"criteriaVersion"`
	ClientMaxAssessments int      `json:"clientMaxAssessments"`
	MaxAssessments       int      `json:"maxAssessments"`
	CurrentAssessments   int      `json:"currentAssessments"`
	NewAssessmentCoolOff int      `json:"newAssessmentCoolOff"`
	Messages             []string `json:"messages"`
}

type Host struct {
	Host          string     `json:"host"`
	Port          int        `json:"port"`
	Protocol      string     `json:"protocol"`
	Status        string     `json:"status"` // "DNS", "IN_PROGRESS", "READY", "ERROR"
	StatusMessage string     `json:"statusMessage"`
	StartTime     int64      `json:"startTime"`
	Endpoints     []Endpoint `json:"endpoints"`
}

type Endpoint struct {
	IPAddress     string `json:"ipAddress"`
	ServerName    string `json:"serverName"`
	StatusMessage string `json:"statusMessage"`
	Grade         string `json:"grade"`    // "A+", "A", "B", "C", etc.
	Progress      int    `json:"progress"` // 0-100
}
