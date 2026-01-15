# Todo API

## Create Todo
- Method: POST
- URL: /todos

Request Body:
{
"text": "string"
}

Response 201:
{
"data": {
"id": number,
"text": string,
"done": boolean
}
}

Response 400:
{
"error": "text is required"
}
