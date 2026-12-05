package assistant

import (
	"encoding/json"
	"fmt"
)

func dispatch[In, Out any](args json.RawMessage, fn func(In) (Out, error)) (any, error) {
	var input In
	if err := json.Unmarshal(args, &input); err != nil {
		return nil, err
	}
	return fn(input)
}

func (c *Coach) Handle(request *Request) (any, error) {
	if err := request.Context.Err(); err != nil {
		return nil, err
	}
	var value any
	var err error
	switch request.Operation {
	case "get_context":
		value, err = dispatch(request.Arguments, c.GetContext)
	case "check_answer":
		value, err = dispatch(request.Arguments, c.CheckAnswer)
	case "get_hint":
		value, err = dispatch(request.Arguments, c.GetHint)
	case "get_progress":
		value = c.Progress()
	case "reply":
		value, err = dispatch(request.Arguments, c.Reply)
	case "submit_attempt":
		value, err = dispatch(request.Arguments, c.Submit)
	case "add_lessons":
		value, err = dispatch(request.Arguments, c.AddLessons)
	default:
		err = fmt.Errorf("unknown operation %q", request.Operation)
	}
	return value, err
}
