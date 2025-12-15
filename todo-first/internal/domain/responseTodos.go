package domain

type ResponseTodosDto struct {
	Id         int        `json:"id"`
	Title      string     `json:"title"`
	Descrition string     `json:"descrition"`
	Completed  bool       `json:"completed"`
	User       *UserShort `json:"user,omitempty"`
}

type UserShort struct {
	Id    int    `json:"id"`
	Email string `json:"email"`
}
