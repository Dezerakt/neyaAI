package vo

type MessageRole string

const (
	MessageRole_System    MessageRole = "system"
	MessageRole_User      MessageRole = "user"
	MessageRole_Assistant MessageRole = "assistant"
	MessageRole_Tool      MessageRole = "tool"
)
