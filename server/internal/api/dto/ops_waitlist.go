package dto

type JoinWaitlistInput struct {
	Body struct {
		Email   string `json:"email" format:"email" maxLength:"320" doc:"Where to send word when the iPhone app is ready."`
		Website string `json:"website,omitempty" maxLength:"200" doc:"Leave empty. A filled value marks a bot and is dropped."`
	}
}

type JoinWaitlistOutput struct{}
