package model

import (
	"time"

	"github.com/httprunner/httprunner/v5/uixt"
	"github.com/httprunner/httprunner/v5/uixt/option"
)

// Summary stores tests summary for current task execution, maybe include one or multiple testcases
type Summary struct {
	Success  bool               `json:"success" yaml:"success"`
	Stat     *Stat              `json:"stat" yaml:"stat"`
	Time     *TestCaseTime      `json:"time" yaml:"time"`
	Platform *Platform          `json:"platform" yaml:"platform"`
	Details  []*TestCaseSummary `json:"details" yaml:"details"`
	RootDir  string             `json:"root_dir,omitempty" yaml:"root_dir,omitempty"`
}

type Stat struct {
	TestCases TestCaseStat `json:"testcases" yaml:"testcases"`
	TestSteps TestStepStat `json:"teststeps" yaml:"teststeps"`
}

type TestCaseStat struct {
	Total   int `json:"total" yaml:"total"`
	Success int `json:"success" yaml:"success"`
	Fail    int `json:"fail" yaml:"fail"`
}

type TestStepStat struct {
	Total     int                       `json:"total" yaml:"total"`
	Successes int                       `json:"successes" yaml:"successes"`
	Failures  int                       `json:"failures" yaml:"failures"`
	Actions   map[option.ActionName]int `json:"actions" yaml:"actions"` // record action stats
}

type TestCaseTime struct {
	StartAt  time.Time `json:"start_at,omitempty" yaml:"start_at,omitempty"`
	Duration float64   `json:"duration,omitempty" yaml:"duration,omitempty"`
}

type Platform struct {
	HttprunnerVersion string `json:"httprunner_version" yaml:"httprunner_version"`
	GoVersion         string `json:"go_version" yaml:"go_version"`
	Platform          string `json:"platform" yaml:"platform"`
}

// TestCaseSummary stores tests summary for one testcase
type TestCaseSummary struct {
	Name    string         `json:"name" yaml:"name"`
	Success bool           `json:"success" yaml:"success"`
	CaseId  string         `json:"case_id,omitempty" yaml:"case_id,omitempty"`
	Stat    *TestStepStat  `json:"stat" yaml:"stat"`
	Time    *TestCaseTime  `json:"time" yaml:"time"`
	InOut   *TestCaseInOut `json:"in_out" yaml:"in_out"`
	Logs    []interface{}  `json:"logs,omitempty" yaml:"logs,omitempty"`
	Records []*StepResult  `json:"records" yaml:"records"`
	RootDir string         `json:"root_dir,omitempty" yaml:"root_dir,omitempty"`
}

type TestCaseInOut struct {
	ConfigVars map[string]interface{} `json:"config_vars" yaml:"config_vars"`
	ExportVars map[string]interface{} `json:"export_vars" yaml:"export_vars"`
}

// StepResult represents one testcase step execution result
type StepResult struct {
	Name        string                 `json:"name" yaml:"name"`
	StartTime   int64                  `json:"start_time" yaml:"time"`
	StepType    StepType               `json:"step_type" yaml:"step_type"`
	Success     bool                   `json:"success" yaml:"success"`
	Elapsed     int64                  `json:"elapsed_ms" yaml:"elapsed_ms"`
	HttpStat    map[string]int64       `json:"httpstat,omitempty" yaml:"httpstat,omitempty"`
	Data        interface{}            `json:"data,omitempty" yaml:"data,omitempty"`
	ContentSize int64                  `json:"content_size,omitempty" yaml:"content_size,omitempty"`
	ExportVars  map[string]interface{} `json:"export_vars,omitempty" yaml:"export_vars,omitempty"`
	Actions     []*ActionResult        `json:"actions,omitempty" yaml:"actions,omitempty"`
	Attachments interface{}            `json:"attachments,omitempty" yaml:"attachments,omitempty"`
}

// ActionResult represents one step action execution result
type ActionResult struct {
	option.MobileAction `json:",inline"`
	StartTime           int64                           `json:"start_time"`
	Elapsed             int64                           `json:"elapsed_ms"`
	Error               string                          `json:"error,omitempty"`
	Plannings           []*uixt.PlanningExecutionResult `json:"plannings,omitempty"`
	AIResult            *uixt.AIExecutionResult         `json:"ai_result,omitempty"`
	uixt.SessionData
	ExtraData interface{} `json:"extra_data,omitempty"`
}

// SessionData stores session data for step actions
type SessionData struct {
	ReqResps   *ReqResps           `json:"req_resps" yaml:"req_resps"`
	Address    *Address            `json:"address,omitempty" yaml:"address,omitempty"`
	Validators []*ValidationResult `json:"validators,omitempty" yaml:"validators,omitempty"`
}

type ReqResps struct {
	Request  interface{} `json:"request" yaml:"request"`
	Response interface{} `json:"response" yaml:"response"`
}

type Address struct {
	ClientIP   string `json:"client_ip,omitempty" yaml:"client_ip,omitempty"`
	ClientPort string `json:"client_port,omitempty" yaml:"client_port,omitempty"`
	ServerIP   string `json:"server_ip,omitempty" yaml:"server_ip,omitempty"`
	ServerPort string `json:"server_port,omitempty" yaml:"server_port,omitempty"`
}

// ValidationResult represents validation result
type ValidationResult struct {
	Validator
	CheckValue  interface{}             `json:"check_value" yaml:"check_value"`
	CheckResult string                  `json:"check_result" yaml:"check_result"`
	AIResult    *uixt.AIExecutionResult `json:"ai_result,omitempty" yaml:"ai_result,omitempty"`
}
