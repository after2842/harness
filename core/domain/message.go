package domain

type Message struct {
    Role    string
    Content string
}

type Request struct {
    Messages []Message
}

type Response struct {
    Message Message
}