package domain

type Message struct {
    Role    string
    Content string
}

type Response struct {
    Message Message
}

type Request struct {
    Messages []Message
}
