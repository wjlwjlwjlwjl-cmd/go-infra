package user

type UserInfo struct {
	UserId      uint    `json:"user_id"`
	Nickname    string  `json:"nickname"`
	Email       string  `json:"email"`
	Description *string `json:"description"`
	School      *string `json:"school"`
	Major       *string `json:"major"`
	Role        int     `json:"role"`
}
