// Copyright 2020 Amazon.com, Inc. or its affiliates. All Rights Reserved.

package events

import (
	"encoding/json"
	"strconv"
)

type KafkaEvent struct {
	EventSource      string                   `json:"eventSource"`
	EventSourceARN   string                   `json:"eventSourceArn"`
	Records          map[string][]KafkaRecord `json:"records"`
	BootstrapServers string                   `json:"bootstrapServers"`
}

type KafkaRecord struct {
	Topic         string                       `json:"topic"`
	Partition     int64                        `json:"partition"`
	Offset        int64                        `json:"offset"`
	Timestamp     MilliSecondsEpochTime        `json:"timestamp"`
	TimestampType string                       `json:"timestampType"`
	Key           string                       `json:"key,omitempty"`
	Value         string                       `json:"value,omitempty"`
	Headers       []map[string]JSONNumberBytes `json:"headers"`
}

// JSONNumberBytes represents array of bytes in Headers field.
type JSONNumberBytes []byte

// MarshalJSON converts byte array into array of signed integers.
func (b JSONNumberBytes) MarshalJSON() ([]byte, error) {
	// Count digits, signs and separators so the output fits in one allocation.
	size := 2
	for _, value := range b {
		n := int8(value)
		switch {
		case n <= -100:
			size += 5
		case n <= -10 || n >= 100:
			size += 4
		case n < 0 || n >= 10:
			size += 3
		default:
			size += 2
		}
	}
	buf := make([]byte, 1, size)
	buf[0] = '['
	for i, value := range b {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = strconv.AppendInt(buf, int64(int8(value)), 10)
	}
	return append(buf, ']'), nil
}

// UnmarshalJSON converts a given json with potential negative values into byte array.
func (b *JSONNumberBytes) UnmarshalJSON(data []byte) error {
	var signedNumbers []int8
	if err := json.Unmarshal(data, &signedNumbers); err != nil {
		return err
	}
	*b = make(JSONNumberBytes, len(signedNumbers))
	for i, value := range signedNumbers {
		(*b)[i] = byte(value)
	}
	return nil
}
