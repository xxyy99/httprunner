package model

// ITestCase represents interface for testcases,
// includes TestCase, TestCasePath and TestCaseJSON
type ITestCase interface {
	GetTestCase() (*TestCase, error)
}

// IConfig represents interface for testcase config
type IConfig interface {
	Get() *TConfig
}

// IStep represents interface for test steps
type IStep interface {
	Name() string
	Type() StepType
	Prepare(interface{}) error
	Run(interface{}) (interface{}, error)
}

// StepType defines the type of step
type StepType string

const (
	StepTypeAPI       StepType = "api"
	StepTypeTestCase  StepType = "testcase"
	StepTypeRequest   StepType = "request"
	StepTypeThinkTime StepType = "think_time"
	StepTypeTransaction StepType = "transaction"
	StepTypeRendezvous  StepType = "rendezvous"
	StepTypeWebSocket   StepType = "websocket"
	StepTypeMobileUI    StepType = "mobile_ui"
	StepTypeShell       StepType = "shell"
)

// TestCase is a container for one testcase, which is used for testcase runner.
// TestCase implements ITestCase interface.
type TestCase struct {
	Config    IConfig `json:"config" yaml:"config"`
	TestSteps []IStep `json:"teststeps" yaml:"teststeps"`
}

func (tc *TestCase) GetTestCase() (*TestCase, error) {
	return tc, nil
}

// define struct for testcase
type TestCaseDef struct {
	Config *TConfig `json:"config" yaml:"config"`
	Steps  []*TStep `json:"teststeps" yaml:"teststeps"`
}

// TStep represents step configuration in testcase definition
type TStep struct {
	StepConfig
	API         interface{} `json:"api,omitempty" yaml:"api,omitempty"`
	TestCase    interface{} `json:"testcase,omitempty" yaml:"testcase,omitempty"`
	ThinkTime   *ThinkTime  `json:"think_time,omitempty" yaml:"think_time,omitempty"`
	Request     *Request    `json:"request,omitempty" yaml:"request,omitempty"`
	Transaction *Transaction `json:"transaction,omitempty" yaml:"transaction,omitempty"`
	Rendezvous  *Rendezvous `json:"rendezvous,omitempty" yaml:"rendezvous,omitempty"`
	WebSocket   *WebSocket  `json:"websocket,omitempty" yaml:"websocket,omitempty"`
	IOS         interface{} `json:"ios,omitempty" yaml:"ios,omitempty"`
	Harmony     interface{} `json:"harmony,omitempty" yaml:"harmony,omitempty"`
	Android     interface{} `json:"android,omitempty" yaml:"android,omitempty"`
	Browser     interface{} `json:"browser,omitempty" yaml:"browser,omitempty"`
	Shell       *Shell      `json:"shell,omitempty" yaml:"shell,omitempty"`
	Validators  []Validator `json:"validators,omitempty" yaml:"validators,omitempty"`
}

// StepConfig defines step configuration
type StepConfig struct {
	Name    string                 `json:"name,omitempty" yaml:"name,omitempty"`
	Continue bool                  `json:"continue,omitempty" yaml:"continue,omitempty"` // continue on failure
	Params  map[string]interface{} `json:"params,omitempty" yaml:"params,omitempty"`
}

// ThinkTime defines think time configuration
type ThinkTime struct {
	Polling  string  `json:"polling,omitempty" yaml:"polling,omitempty"`
	Duration float64 `json:"duration,omitempty" yaml:"duration,omitempty"`
}

// Transaction defines transaction configuration
type Transaction struct {
	Name string `json:"name" yaml:"name"`
}

// Rendezvous defines rendezvous point configuration
type Rendezvous struct {
	Name string `json:"name" yaml:"name"`
}

// WebSocket defines websocket configuration
type WebSocket struct {
	Url     string      `json:"url" yaml:"url"`
	Message interface{} `json:"message,omitempty" yaml:"message,omitempty"`
}

// Shell defines shell command configuration
type Shell struct {
	Command string `json:"command" yaml:"command"`
}

// Validator defines validation rule
type Validator struct {
	Check string      `json:"check" yaml:"check"`
	Expect interface{} `json:"expect" yaml:"expect"`
	AssertMethod string `json:"assert_method,omitempty" yaml:"assert_method,omitempty"`
}

// Request defines HTTP request configuration
type Request struct {
	Method         HTTPMethod             `json:"method" yaml:"method"` // required
	URL            string                 `json:"url" yaml:"url"`       // required
	HTTP2          bool                   `json:"http2,omitempty" yaml:"http2,omitempty"`
	Params         map[string]interface{} `json:"params,omitempty" yaml:"params,omitempty"`
	Headers        map[string]string      `json:"headers,omitempty" yaml:"headers,omitempty"`
	Cookies        map[string]string      `json:"cookies,omitempty" yaml:"cookies,omitempty"`
	Body           interface{}            `json:"body,omitempty" yaml:"body,omitempty"`
	Json           interface{}            `json:"json,omitempty" yaml:"json,omitempty"`
	Data           interface{}            `json:"data,omitempty" yaml:"data,omitempty"`
	Timeout        float64                `json:"timeout,omitempty" yaml:"timeout,omitempty"` // timeout in seconds
	AllowRedirects bool                   `json:"allow_redirects,omitempty" yaml:"allow_redirects,omitempty"`
	Verify         bool                   `json:"verify,omitempty" yaml:"verify,omitempty"`
	Upload         map[string]interface{} `json:"upload,omitempty" yaml:"upload,omitempty"`
}

// HTTPMethod defines HTTP method type
type HTTPMethod string

const (
	HTTPMethodGET     HTTPMethod = "GET"
	HTTPMethodPOST    HTTPMethod = "POST"
	HTTPMethodPUT     HTTPMethod = "PUT"
	HTTPMethodDELETE  HTTPMethod = "DELETE"
	HTTPMethodPATCH   HTTPMethod = "PATCH"
	HTTPMethodHEAD    HTTPMethod = "HEAD"
	HTTPMethodOPTIONS HTTPMethod = "OPTIONS"
)

// TConfig defines testcase configuration
type TConfig struct {
	Name              string                         `json:"name" yaml:"name"` // required
	Verify            bool                           `json:"verify,omitempty" yaml:"verify,omitempty"`
	BaseURL           string                         `json:"base_url,omitempty" yaml:"base_url,omitempty"`
	Headers           map[string]string              `json:"headers,omitempty" yaml:"headers,omitempty"`
	Environs          map[string]string              `json:"environs,omitempty" yaml:"environs,omitempty"`
	Variables         map[string]interface{}         `json:"variables,omitempty" yaml:"variables,omitempty"`
	Parameters        map[string]interface{}         `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	RequestTimeout    float32                        `json:"request_timeout,omitempty" yaml:"request_timeout,omitempty"`
	CaseTimeout       float32                        `json:"case_timeout,omitempty" yaml:"case_timeout,omitempty"`
	Export            []string                       `json:"export,omitempty" yaml:"export,omitempty"`
	Weight            int                            `json:"weight,omitempty" yaml:"weight,omitempty"`
	Path              string                         `json:"path,omitempty" yaml:"path,omitempty"`
	AntiRisk          bool                           `json:"anti_risk,omitempty" yaml:"anti_risk,omitempty"`
	AutoPopupHandler  bool                           `json:"auto_popup_handler,omitempty" yaml:"auto_popup_handler,omitempty"`
}

func (c *TConfig) Get() *TConfig {
	return c
}
