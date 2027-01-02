package events

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"testing"

	tst "github.com/aws/aws-lambda-go/events/test"
)

func TestCloudwatchLogs(t *testing.T) {
	for _, test := range []struct {
		name                      string
		eventJSON                 string
		expectError               bool
		expectCloudwatchEventData CloudwatchLogsEvent
	}{
		{"Well formed cloudwatch event",
			"./testdata/cloudwatch-logs-event.json",
			false,
			CloudwatchLogsEvent{
				AWSLogs: CloudwatchLogsRawData{
					Data: "H4sIAAAAAAAAAHWPwQqCQBCGX0Xm7EFtK+smZBEUgXoLCdMhFtKV3akI8d0bLYmibvPPN3wz00CJxmQnTO41whwWQRIctmEcB6sQbFC3CjW3XW8kxpOpP+OC22d1Wml1qZkQGtoMsScxaczKN3plG8zlaHIta5KqWsozoTYw3/djzwhpLwivWFGHGpAFe7DL68JlBUk+l7KSN7tCOEJ4M3/qOI49vMHj+zCKdlFqLaU2ZHV2a4Ct/an0/ivdX8oYc1UVX860fQDQiMdxRQEAAA==",
				},
			},
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			inputJSON := tst.ReadJSONFromFile(t, test.eventJSON)

			var inputEvent CloudwatchLogsEvent
			err := json.Unmarshal(inputJSON, &inputEvent)

			if err != nil && !test.expectError {
				t.Errorf("could not unmarshal event. details: %v", err)
			}

			if err == nil && test.expectError {
				t.Errorf("expected parse error")
			}

			if !reflect.DeepEqual(test.expectCloudwatchEventData, inputEvent) {
				t.Errorf("expected: %+v, received: %v", test.expectCloudwatchEventData, inputEvent)
			}
		})
	}
}

func TestCloudwatchLogsParse(t *testing.T) {
	for _, test := range []struct {
		name                     string
		eventJSON                string
		expectError              bool
		expectCloudwatchLogsData CloudwatchLogsData
	}{
		{"Well formed cloudwatch event",
			"./testdata/cloudwatch-logs-event.json",
			false,
			CloudwatchLogsData{
				Owner:     "123456789123",
				LogGroup:  "testLogGroup",
				LogStream: "testLogStream",
				SubscriptionFilters: []string{
					"testFilter",
				},
				MessageType: "DATA_MESSAGE",
				LogEvents: []CloudwatchLogsLogEvent{
					{ID: "eventId1", Timestamp: 1440442987000, Message: "[ERROR] First test message"},
					{ID: "eventId2", Timestamp: 1440442987001, Message: "[ERROR] Second test message"},
				},
			},
		},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			inputJSON := tst.ReadJSONFromFile(t, test.eventJSON)

			var inputEvent CloudwatchLogsEvent
			if err := json.Unmarshal(inputJSON, &inputEvent); err != nil {
				t.Errorf("could not unmarshal event. details: %v", err)
			}

			d, err := inputEvent.AWSLogs.Parse()
			if err != nil {
				if !test.expectError {
					t.Errorf("unexpected error: %+v", err)
				}
			}

			if err == nil && !reflect.DeepEqual(test.expectCloudwatchLogsData, d) {
				t.Errorf("expected: %+v, received: %v", test.expectCloudwatchLogsData, d)
			}

			if err == nil && test.expectError {
				t.Errorf("expected error")
			}
		})
	}
}

func TestCloudwatchLogsParseKinesisData(t *testing.T) {
	input := tst.ReadJSONFromFile(t, "./testdata/cloudwatch-logs-event.json")
	var direct CloudwatchLogsEvent
	if err := json.Unmarshal(input, &direct); err != nil {
		t.Fatal(err)
	}
	want, err := direct.AWSLogs.Parse()
	if err != nil {
		t.Fatal(err)
	}

	// Kinesis stores the same base64 string on the wire, but its Go event
	// type decodes the field into []byte during unmarshaling.
	var event KinesisEvent
	if err := json.Unmarshal([]byte(`{"Records":[{"kinesis":{"data":"`+direct.AWSLogs.Data+`"}}]}`), &event); err != nil {
		t.Fatal(err)
	}
	got, err := (CloudwatchLogsRawData{Data: string(event.Records[0].Kinesis.Data)}).Parse()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Kinesis data parsed as %+v, want %+v", got, want)
	}
}

func TestCloudwatchLogsParseMalformedData(t *testing.T) {
	if _, err := (CloudwatchLogsRawData{Data: "not base64!"}).Parse(); !errors.Is(err, base64.CorruptInputError(3)) {
		t.Errorf("expected base64 error at byte 3, got %v", err)
	}
	if _, err := (CloudwatchLogsRawData{Data: "\x1f\x8b"}).Parse(); err == nil {
		t.Error("expected an error for a truncated gzip header")
	}
}

func TestCloudwatchLogsParseTruncatedTrailer(t *testing.T) {
	var event CloudwatchLogsEvent
	if err := json.Unmarshal(tst.ReadJSONFromFile(t, "./testdata/cloudwatch-logs-event.json"), &event); err != nil {
		t.Fatal(err)
	}
	data, err := base64.StdEncoding.DecodeString(event.AWSLogs.Data)
	if err != nil {
		t.Fatal(err)
	}
	data = data[:len(data)-1]
	for name, input := range map[string]string{
		"kinesis": string(data),
		"direct":  base64.StdEncoding.EncodeToString(data),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := (CloudwatchLogsRawData{Data: input}).Parse(); !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Errorf("expected a truncated stream error, got %v", err)
			}
		})
	}
}
