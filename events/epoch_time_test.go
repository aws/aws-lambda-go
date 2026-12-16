// Copyright 2017 Amazon.com, Inc. or its affiliates. All Rights Reserved.
package events

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestUnmarshalSecondsEpochTime(t *testing.T) {

	input := []byte("1480641523.476")

	var epoch SecondsEpochTime
	if err := json.Unmarshal(input, &epoch); err != nil {
		t.Errorf("unmarshal failed. details: %v", err)
	}

	utc := epoch.UTC()
	assert.Equal(t, 2016, utc.Year())
	assert.Equal(t, time.Month(12), utc.Month())
	assert.Equal(t, 2, utc.Day())
	assert.Equal(t, 1, utc.Hour())
	assert.Equal(t, 18, utc.Minute())
	assert.Equal(t, 43, utc.Second())
	assert.Equal(t, 476, utc.Nanosecond()/1000000)
}

func TestMarshalSecondsEpochTime(t *testing.T) {
	timestamp := SecondsEpochTime{time.Date(2016, time.Month(12), 2, 1, 18, 43, 476*1000000, time.UTC)}

	marshaled, err := json.Marshal(timestamp)
	if err != nil {
		t.Errorf("marshal failed. details: %v", err)
	}

	assert.Equal(t, "1480641523.476", string(marshaled))
}

func TestUnmarshalMilliSecondsEpochTime(t *testing.T) {

	input := []byte("1480641523476")

	var epoch MilliSecondsEpochTime
	if err := json.Unmarshal(input, &epoch); err != nil {
		t.Errorf("unmarshal failed. details: %v", err)
	}

	utc := epoch.UTC()
	assert.Equal(t, 2016, utc.Year())
	assert.Equal(t, time.Month(12), utc.Month())
	assert.Equal(t, 2, utc.Day())
	assert.Equal(t, 1, utc.Hour())
	assert.Equal(t, 18, utc.Minute())
	assert.Equal(t, 43, utc.Second())
	assert.Equal(t, 476, utc.Nanosecond()/1000000)
}

func TestMarshalMilliSecondsEpochTime(t *testing.T) {
	timestamp := MilliSecondsEpochTime{time.Date(2016, time.Month(12), 2, 1, 18, 43, 476*1000000, time.UTC)}

	marshaled, err := json.Marshal(timestamp)
	if err != nil {
		t.Errorf("marshal failed. details: %v", err)
	}

	assert.Equal(t, "1480641523476", string(marshaled))
}

func TestEpochTimeMarshalOutsideUnixNanoRange(t *testing.T) {
	for _, tm := range []time.Time{
		{},
		time.Date(1600, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2300, time.January, 1, 0, 0, 0, 500*1000000, time.UTC),
	} {
		marshaled, err := json.Marshal(MilliSecondsEpochTime{tm})
		assert.NoError(t, err)
		assert.Equal(t, strconv.FormatInt(tm.UnixMilli(), 10), string(marshaled))
		var ms MilliSecondsEpochTime
		assert.NoError(t, json.Unmarshal(marshaled, &ms))
		assert.True(t, tm.Equal(ms.Time), "milliseconds round trip of %v gave %v", tm, ms.Time)

		marshaled, err = json.Marshal(SecondsEpochTime{tm})
		assert.NoError(t, err)
		var s SecondsEpochTime
		assert.NoError(t, json.Unmarshal(marshaled, &s))
		assert.True(t, tm.Equal(s.Time), "seconds round trip of %v gave %v", tm, s.Time)
	}
}
