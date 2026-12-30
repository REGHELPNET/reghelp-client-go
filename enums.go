package reghelp

// TaskStatus is the lifecycle state of an asynchronous REGHelp task.
type TaskStatus string

const (
	TaskStatusWait       TaskStatus = "wait"
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusSubmitted  TaskStatus = "submitted"
	TaskStatusRunning    TaskStatus = "running"
	TaskStatusProcessing TaskStatus = "processing"
	TaskStatusDone       TaskStatus = "done"
	TaskStatusError      TaskStatus = "error"
	// TaskStatusTimeout is reported only for email tasks, when the
	// verification code did not arrive in time. Handle it like TaskStatusError.
	TaskStatusTimeout TaskStatus = "timeout"
)

// IsTerminal reports whether the task has reached a final state: done, error
// or timeout.
func (s TaskStatus) IsTerminal() bool {
	return s == TaskStatusDone || s == TaskStatusError || s == TaskStatusTimeout
}

// ProxyType identifies a proxy scheme accepted by ProxyConfig.
type ProxyType string

const (
	ProxyTypeHTTP   ProxyType = "http"
	ProxyTypeHTTPS  ProxyType = "https"
	ProxyTypeSOCKS4 ProxyType = "socks4"
	ProxyTypeSOCKS5 ProxyType = "socks5"
)

// AppDevice identifies the target mobile platform of a request.
type AppDevice string

const (
	AppDeviceIOS     AppDevice = "iOS"
	AppDeviceAndroid AppDevice = "Android"
)

// EmailType selects the temporary email provider.
type EmailType string

const (
	EmailTypeICloud EmailType = "icloud"
	EmailTypeGmail  EmailType = "gmail"
)

// IntegrityTokenType selects the Play Integrity request.
//
// Classic is the default classic request and is sent by omitting the `type`
// parameter. Std selects the standard request with `type=std`.
type IntegrityTokenType string

const (
	IntegrityTokenTypeClassic IntegrityTokenType = "classic"
	IntegrityTokenTypeStd     IntegrityTokenType = "std"
)

// PushStatusType is the failure reason reported with SetPushStatus.
type PushStatusType string

const (
	PushStatusTypeNoSMS  PushStatusType = "NOSMS"
	PushStatusTypeFlood  PushStatusType = "FLOOD"
	PushStatusTypeBanned PushStatusType = "BANNED"
	PushStatusType2FA    PushStatusType = "2FA"
)

// Service identifies a polled service for WaitForResult.
type Service string

const (
	ServicePush        Service = "push"
	ServiceEmail       Service = "email"
	ServiceIntegrity   Service = "integrity"
	ServiceRecaptcha   Service = "recaptcha"
	ServiceVoIP        Service = "voip"
	ServiceAttestation Service = "attestation"
)
