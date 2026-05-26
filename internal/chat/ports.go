package chat

/*
* This file represents the interfaces/dependencies needed by the use case.
*
* So these PORTS are meant to be implemented at its specific adapters later on following the
* Hexagonal architecture. Which means, the system doesnt adapt to outside infra,
* outside infra must adapt to CORE application
 */
type AiResponder interface {
	GenerateReply(message ChatMessage) (ChatResponse, error)
}
