package reghelp

import "time"

// EmailStockResponse is an inventory observation, without address reservation or charge.
type EmailStockResponse struct {
	Status    string    `json:"status"`
	Service   EmailType `json:"service"`
	AppName   string    `json:"appName"`   // canonical application code
	Count     int64     `json:"count"`     // zero is a valid available count
	UpdatedAt time.Time `json:"updatedAt"` // UTC inventory observation timestamp
}

// BalanceResponse is the result of GetBalance.
type BalanceResponse struct {
	Status   string  `json:"status"`
	Balance  float64 `json:"balance"`
	Currency string  `json:"currency"`
}

// TokenResponse is the create-task response of the Push, VoIP, Integrity,
// Attestation and reCAPTCHA Mobile getToken endpoints.
type TokenResponse struct {
	Status  string  `json:"status"`
	ID      string  `json:"id"`
	Service string  `json:"service"`
	Product string  `json:"product"`
	Price   float64 `json:"price"`
	Balance float64 `json:"balance"`
}

// EmailGetResponse is the result of GetEmail (the email is allocated immediately;
// the verification code is retrieved later via WaitForResult / GetEmailStatus).
type EmailGetResponse struct {
	Status  string  `json:"status"`
	ID      string  `json:"id"`
	Email   string  `json:"email"`
	Service string  `json:"service"`
	Product string  `json:"product"`
	Price   float64 `json:"price"`
	Balance float64 `json:"balance"`
}

// StatusResponse is the common part of the task status responses. Concrete
// token / code fields are populated only when Status == TaskStatusDone; on
// TaskStatusError and TaskStatusTimeout, Message carries the reason.
type StatusResponse struct {
	ID      string     `json:"id"`
	Status  TaskStatus `json:"status"`
	Message string     `json:"message,omitempty"`
}

// PushStatusResponse is the push.getStatus result.
type PushStatusResponse struct {
	StatusResponse
	Token string `json:"token,omitempty"`
}

// ReceivedPush is one notification received on an issued push token.
type ReceivedPush struct {
	ReceivedAt time.Time `json:"receivedAt"`
	// PushType is the APNs notification type, 8 for a message; 0 when absent,
	// which is always the case on FCM.
	PushType  int    `json:"pushType,omitempty"`
	MessageID string `json:"messageId"`
	// Payload is the body as the transport delivered it. When the token was
	// registered with a secret (required for FCM and VoIP), the ciphertext
	// arrives in a "p" field and only that key reads it; without one the alert
	// is in the clear. The transport may add keys of its own next to "p": on
	// FCM that is "google.c.sender.id". A body that is not a JSON object
	// arrives as {"raw": "<base64>"}.
	Payload map[string]any `json:"payload,omitempty"`
}

// PushListResponse is the push.getPushes result: the notifications received on
// the token of one push task.
//
// The paid result of a push task is the token; reading notifications never
// changes the task, charges or refunds.
//
// Status is a plain string rather than [TaskStatus] so a value this client does
// not know cannot turn a readable answer into a decode error; it still compares
// equal to the TaskStatus constants.
type PushListResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	// Pushes holds up to 8 most recent bodies, in arrival order.
	Pushes []ReceivedPush `json:"pushes,omitempty"`
	// PushesUntil is the end of reception, UTC. Nil means this task has no
	// reception and no notification will appear for it; that is a normal
	// answer, not an error.
	PushesUntil *time.Time `json:"pushesUntil,omitempty"`
	// PushesClosed is set once reception has ended: "window" when its time
	// ran out, another code when it stopped earlier.
	PushesClosed string `json:"pushesClosed,omitempty"`
	// PushesCount is everything that arrived, bodies already dropped included.
	PushesCount int `json:"pushesCount"`
}

// Listened reports whether this task has reception at all.
func (r *PushListResponse) Listened() bool { return r.PushesUntil != nil }

// Finished reports whether nothing more can arrive, so polling can stop.
func (r *PushListResponse) Finished() bool { return r.PushesClosed != "" }

// Dropped reports how many bodies arrived but are no longer stored.
func (r *PushListResponse) Dropped() int {
	if n := r.PushesCount - len(r.Pushes); n > 0 {
		return n
	}
	return 0
}

// VoipStatusResponse is the pushVoip.getStatus result.
type VoipStatusResponse struct {
	StatusResponse
	Token string `json:"token,omitempty"`
}

// EmailStatusResponse is the email.getStatus result.
type EmailStatusResponse struct {
	StatusResponse
	Email string `json:"email,omitempty"`
	Code  string `json:"code,omitempty"`
}

// IntegrityStatusResponse is the integrity.getStatus result.
type IntegrityStatusResponse struct {
	StatusResponse
	Token string `json:"token,omitempty"`
}

// RecaptchaMobileStatusResponse is the RecaptchaMobile.getStatus result.
type RecaptchaMobileStatusResponse struct {
	StatusResponse
	Token string `json:"token,omitempty"`
}

// AttestationStatusResponse is the attestation.getStatus result.
//
// On TaskStatusDone it carries the X.509 certificate chain (base64 of the
// concatenated DER), the optional ECDSA signature over the request's Enc
// field, and the leaf private key (base64 PKCS#8). KeyboxDeviceID is always
// empty here and kept for compatibility; the registrar API reports it for
// bound sessions.
type AttestationStatusResponse struct {
	StatusResponse
	Authorization     string `json:"authorization,omitempty"`
	Sign              string `json:"sign,omitempty"`
	LeafPrivateKeyB64 string `json:"leafPrivateKeyB64,omitempty"`
	KeyboxDeviceID    string `json:"keyboxDeviceId,omitempty"`
}

// AnyStatus is the return type of WaitForResult — one of *PushStatusResponse,
// *VoipStatusResponse, *EmailStatusResponse, *IntegrityStatusResponse,
// *RecaptchaMobileStatusResponse, *AttestationStatusResponse.
type AnyStatus interface {
	getStatus() TaskStatus
}

func (s *PushStatusResponse) getStatus() TaskStatus            { return s.Status }
func (s *VoipStatusResponse) getStatus() TaskStatus            { return s.Status }
func (s *EmailStatusResponse) getStatus() TaskStatus           { return s.Status }
func (s *IntegrityStatusResponse) getStatus() TaskStatus       { return s.Status }
func (s *RecaptchaMobileStatusResponse) getStatus() TaskStatus { return s.Status }
func (s *AttestationStatusResponse) getStatus() TaskStatus     { return s.Status }
