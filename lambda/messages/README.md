# Overview

[![Go Reference](https://pkg.go.dev/badge/github.com/aws/aws-lambda-go/lambda/messages.svg)](https://pkg.go.dev/github.com/aws/aws-lambda-go/lambda/messages)

## Invocation errors

When a handler panics, the Go runtime client sends a JSON error to the
[Lambda Runtime API](https://docs.aws.amazon.com/lambda/latest/dg/runtimes-api.html).
For example, `panic("boom")` produces an error like this (one frame shown):

```json
{
  "errorMessage": "boom",
  "errorType": "string",
  "stackTrace": [
    {"path": "main.go", "line": 42, "label": "handler"}
  ]
}
```

Each entry in `stackTrace` is an object with a file path (`path`), a line
number (`line`), and a function name (`label`). If you decode errors from
multiple runtimes, account for these objects as well as the strings shown
in the Runtime API reference.

When a handler returns an ordinary Go error, the client omits `stackTrace`.
