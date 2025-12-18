package response

// Email defines the structure for an email response
type Email struct {
	To      string `json:"to"`      // The recipient of the email
	Subject string `json:"subject"` // The subject of the email
	Body    string `json:"body"`    // The content of the email
}
