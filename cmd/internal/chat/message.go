package chat

/*
* This is a use cases file. its inside the package chat so its content can be accessible
* anywhere from thus package.
*
* This specific file represents the Chat's message data shape
 */

// for messages sent by user
type ChatMessage struct {
	Content string
}

// for responses received from app
type ChatResponse struct {
	Content string
}
