package text

// Template stub for reply strings.
type Replies struct {
	Start             string
	EnterKey          string
	EnterKeySuccess   string
	EnterKeyWrong     string
	KeyAlreadyEntered string
	Error             string
}

func NewReplies() *Replies {
	return &Replies{
		Start:             "Hello!",
		EnterKey:          "EnterKey!",
		EnterKeySuccess:   "EnterKeySuccess!",
		KeyAlreadyEntered: "Activation key already provided!",
		EnterKeyWrong:     "EnterKeyWrong!",
		Error:             "Error!",
	}
}
